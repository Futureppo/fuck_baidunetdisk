package main

import (
	"bufio"
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"fuck_baidunetdisk/internal/filetxn"
)

const (
	clientHost       = "pan.baidu.com"
	defaultSeconds   = 600
	maxRewriteBody   = 8 << 20
	guideFakeID      = "9000000001"
	guideFakeEndTime = 1893456000
	hostsMarkerBegin = "# fuck_baidunetdisk begin"
	hostsMarkerEnd   = "# fuck_baidunetdisk end"
)

// Exit codes reported by the program.
const (
	ExitOK            = 0
	ExitFailure       = 1
	ExitIncomplete    = 2
	ExitRestartFailed = 3
)

var version = "dev"

var errUserCancel = errors.New("用户取消")

var stdinReader = bufio.NewReader(os.Stdin)

var logMu sync.Mutex

func logLine(format string, args ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	fmt.Printf("%s [网盘提速] %s\n", time.Now().Format("15:04:05"), fmt.Sprintf(format, args...))
}

// RestoreError distinguishes "configuration still modified" from "configuration
// restored but the client failed to restart".
type RestoreError struct {
	ConfigErr  error
	RestartErr error
}

func (e *RestoreError) Error() string {
	switch {
	case e.ConfigErr != nil && e.RestartErr != nil:
		return fmt.Sprintf("配置恢复失败：%v；客户端重启失败：%v", e.ConfigErr, e.RestartErr)
	case e.ConfigErr != nil:
		return fmt.Sprintf("配置恢复失败：%v", e.ConfigErr)
	case e.RestartErr != nil:
		return fmt.Sprintf("配置已恢复，但客户端重启失败：%v", e.RestartErr)
	}
	return "恢复失败"
}

func (e *RestoreError) Unwrap() error {
	if e.ConfigErr != nil {
		return e.ConfigErr
	}
	return e.RestartErr
}

// ExitCodeFor maps an error to the documented process exit code.
func ExitCodeFor(err error) int {
	if err == nil {
		return ExitOK
	}
	var re *RestoreError
	if errors.As(err, &re) {
		if re.ConfigErr != nil {
			return ExitIncomplete
		}
		if re.RestartErr != nil {
			return ExitRestartFailed
		}
	}
	return ExitFailure
}

func promptSeconds() int {
	fmt.Printf("请输入提速时长（秒，默认 %d）：", defaultSeconds)
	line, _ := stdinReader.ReadString('\n')
	line = strings.TrimSpace(line)
	if line == "" {
		return defaultSeconds
	}
	v, err := strconv.Atoi(line)
	if err != nil || v <= 0 {
		fmt.Println("输入无效，将使用默认值", defaultSeconds, "秒")
		return defaultSeconds
	}
	return v
}

func pause() {
	fmt.Print("按回车键退出...")
	stdinReader.ReadString('\n')
}

func ensureCAAt(path string) (*x509.Certificate, crypto.Signer, []byte, bool, error) {
	if data, err := os.ReadFile(path); err == nil {
		if cert, key, err := parseCA(data); err == nil {
			return cert, key, pemEncodeCert(cert.Raw), false, nil
		}
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, false, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, nil, false, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "fuck_baidunetdisk Local CA", Organization: []string{"Futureppo"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, nil, nil, false, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, nil, false, err
	}
	pemData := pemEncodeCA(der, key)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, nil, nil, false, err
	}
	if err := filetxn.AtomicReplace(path, pemData, 0o600, -1, -1); err != nil {
		return nil, nil, nil, false, err
	}
	return cert, key, pemEncodeCert(der), true, nil
}

func pemEncodeCA(der []byte, key crypto.Signer) []byte {
	var buf bytes.Buffer
	pem.Encode(&buf, &pem.Block{Type: "CERTIFICATE", Bytes: der})
	var keyDER []byte
	switch k := key.(type) {
	case *ecdsa.PrivateKey:
		keyDER, _ = x509.MarshalECPrivateKey(k)
		pem.Encode(&buf, &pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	default:
		keyDER, _ = x509.MarshalPKCS8PrivateKey(k)
		pem.Encode(&buf, &pem.Block{Type: "PRIVATE KEY", Bytes: keyDER})
	}
	return buf.Bytes()
}

func parseCA(data []byte) (*x509.Certificate, crypto.Signer, error) {
	var cert *x509.Certificate
	var key crypto.Signer
	for {
		block, rest := pem.Decode(data)
		if block == nil {
			break
		}
		data = rest
		switch block.Type {
		case "CERTIFICATE":
			c, err := x509.ParseCertificate(block.Bytes)
			if err == nil {
				cert = c
			}
		case "PRIVATE KEY":
			k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
			if err == nil {
				if s, ok := k.(crypto.Signer); ok {
					key = s
				}
			}
		case "RSA PRIVATE KEY":
			k, err := x509.ParsePKCS1PrivateKey(block.Bytes)
			if err == nil {
				key = k
			}
		case "EC PRIVATE KEY":
			k, err := x509.ParseECPrivateKey(block.Bytes)
			if err == nil {
				key = k
			}
		}
	}
	if cert == nil || key == nil {
		return nil, nil, errors.New("CA 证书文件无效")
	}
	return cert, key, nil
}

func pemEncodeCert(der []byte) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func makeLeafCert(ca *x509.Certificate, caKey crypto.Signer) (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: clientHost},
		DNSNames:              []string{clientHost},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(2, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return tls.Certificate{}, err
	}
	certPEM := pemEncodeCert(der)
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	return tls.X509KeyPair(certPEM, keyPEM)
}

func copyHeaders(dst, src http.Header) {
	hop := map[string]bool{
		"connection":          true,
		"keep-alive":          true,
		"proxy-authenticate":  true,
		"proxy-authorization": true,
		"te":                  true,
		"trailer":             true,
		"transfer-encoding":   true,
		"upgrade":             true,
		"proxy-connection":    true,
	}
	for key, values := range src {
		if hop[strings.ToLower(key)] {
			continue
		}
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}

func hostOnly(hostport string) string {
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return h
	}
	return hostport
}

func rewriteTarget(req *http.Request) string {
	host := req.URL.Hostname()
	if host == "" {
		host = hostOnly(req.Host)
	}
	if !strings.EqualFold(host, clientHost) {
		return ""
	}
	q := req.URL.Query()
	switch req.URL.Path {
	case "/rest/2.0/membership/product":
		if q.Get("method") == "strategyguideconfig" && q.Get("sid") == "22" {
			return "guide"
		}
	case "/rest/2.0/membership/priviledge":
		if q.Get("method") == "consume" && q.Get("type") == "1" {
			return "consume"
		}
	}
	return ""
}

func rewriteGuide(body []byte) []byte {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var root map[string]any
	if err := dec.Decode(&root); err != nil {
		return body
	}
	if ec, ok := root["error_code"].(json.Number); ok && ec.String() != "0" {
		return body
	}
	cfg, ok := root["config"].(map[string]any)
	if !ok {
		cfg = map[string]any{}
		root["config"] = cfg
	}
	pi, ok := cfg["priviledge_info"].(map[string]any)
	if !ok {
		pi = map[string]any{}
		cfg["priviledge_info"] = pi
	}
	pl, ok := pi["priviledge_list"].(map[string]any)
	if !ok {
		pl = map[string]any{}
		pi["priviledge_list"] = pl
	}
	pl["not_consume_priviledge_list"] = []any{map[string]any{
		"id":               guideFakeID,
		"object_id":        guideFakeID,
		"object_type":      1,
		"object_name":      "极速下载券",
		"object_endtime":   guideFakeEndTime,
		"object_starttime": 1796000000,
		"status":           0,
		"count":            10,
	}}
	pi["priviledge_num"] = 10
	tray, ok := cfg["tray_sub_tip"].(map[string]any)
	if !ok {
		tray = map[string]any{}
		cfg["tray_sub_tip"] = tray
	}
	tray["priviledge_sub_tip"] = map[string]any{
		"content":     "你10有极速下载券待使用",
		"content_ext": "你有10个<em>极速下载券</em>待使用（<em>2030-01-01 00:00之前有效</em>）",
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(root); err != nil {
		return body
	}
	return bytes.TrimRight(buf.Bytes(), "\n")
}

func consumeBody(duration int64) []byte {
	token := make([]byte, 32)
	rand.Read(token)
	obj := map[string]any{
		"error_code": 0,
		"error_msg":  "",
		"request_id": 0,
		"sub_code":   0,
		"speed_ret": map[string]any{
			"timestamp": time.Now().Unix(),
			"duration":  int(duration),
			"token":     hex.EncodeToString(token),
		},
	}
	data, _ := json.Marshal(obj)
	return data
}

func writeProxyError(conn net.Conn, status int, err error) {
	if err == nil {
		err = errors.New("未知错误")
	}
	body := fmt.Sprintf("代理错误：%v", err)
	fmt.Fprintf(conn, "HTTP/1.1 %d %s\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: %d\r\n\r\n%s",
		status, http.StatusText(status), len(body), body)
}

// loggingBody streams a response body to the client unchanged while recording
// the complete body for diagnostics. It never alters Content-Length or bytes.
type loggingBody struct {
	rc     io.ReadCloser
	buf    bytes.Buffer
	status int
	once   sync.Once
}

func newLoggingBody(rc io.ReadCloser, status int) io.ReadCloser {
	return &loggingBody{rc: rc, status: status}
}

func (b *loggingBody) Read(p []byte) (int, error) {
	n, err := b.rc.Read(p)
	if n > 0 {
		b.buf.Write(p[:n])
	}
	if err == io.EOF {
		b.flush()
	}
	return n, err
}

func (b *loggingBody) Close() error {
	b.flush()
	return b.rc.Close()
}

func (b *loggingBody) flush() {
	b.once.Do(func() {
		logLine("错误响应 %d：%s", b.status, b.buf.String())
	})
}

// hostsBlockRange locates the single begin/end marker pair among lines.
func hostsBlockRange(lines []string) (begin, end int, found bool, err error) {
	begin, end = -1, -1
	for i, line := range lines {
		switch strings.TrimSpace(line) {
		case hostsMarkerBegin:
			if begin >= 0 {
				return -1, -1, false, errors.New("hosts 中存在重复的 begin 标记")
			}
			begin = i
		case hostsMarkerEnd:
			if end >= 0 {
				return -1, -1, false, errors.New("hosts 中存在重复的 end 标记")
			}
			end = i
		}
	}
	if begin < 0 && end < 0 {
		return -1, -1, false, nil
	}
	if begin < 0 || end < 0 {
		return -1, -1, false, errors.New("hosts 中 begin/end 标记不配对")
	}
	if begin > end {
		return -1, -1, false, errors.New("hosts 中 begin/end 标记顺序错误")
	}
	return begin, end, true, nil
}

// stripHostsBlock removes this tool's marker block from text. When the markers
// are damaged it returns an error and the original text untouched.
func stripHostsBlock(text string) (string, bool, error) {
	lines := strings.Split(text, "\n")
	begin, end, found, err := hostsBlockRange(lines)
	if err != nil {
		return text, false, err
	}
	if !found {
		return text, false, nil
	}
	out := make([]string, 0, len(lines))
	out = append(out, lines[:begin]...)
	out = append(out, lines[end+1:]...)
	return strings.Join(out, "\n"), true, nil
}

// buildHostsContent prepends this tool's block, replacing any existing block.
func buildHostsContent(current string) (string, error) {
	rest, _, err := stripHostsBlock(current)
	if err != nil {
		return "", err
	}
	rest = strings.TrimRight(rest, "\n")
	var b strings.Builder
	b.WriteString(hostsMarkerBegin)
	b.WriteString("\n127.0.0.1 ")
	b.WriteString(clientHost)
	b.WriteString("\n::1 ")
	b.WriteString(clientHost)
	b.WriteString("\n")
	b.WriteString(hostsMarkerEnd)
	b.WriteString("\n")
	if rest != "" {
		b.WriteString("\n")
		b.WriteString(rest)
		b.WriteString("\n")
	} else {
		b.WriteString("\n")
	}
	return b.String(), nil
}
