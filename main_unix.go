//go:build darwin || linux

package main

import (
	"bufio"
	"bytes"
	"context"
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
	"flag"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/net/http2"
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

var version = "dev"

var stdinReader = bufio.NewReader(os.Stdin)

type clientInfo struct {
	Root      string
	Exe       string
	AppPath   string
	Resources string
	Name      string
}

type app struct {
	duration    atomic.Int64
	caCert      *x509.Certificate
	caKey       crypto.Signer
	caPEM       []byte
	leaf        tls.Certificate
	transport   *http.Transport
	realIPs     []string
	client      clientInfo
	user        string
	hostsPath   string
	hostsBackup string
	servers     []*http.Server
	listeners   []net.Listener
	shutOnce    sync.Once
}

func banner() {
	fmt.Printf("fuck_baidunetdisk %s - 百度网盘提速工具（macOS/Linux）\n", version)
	fmt.Println("作者：Futureppo | GitHub：https://github.com/Futureppo")
	fmt.Println()
	fmt.Println("==================== 免责声明 ====================")
	fmt.Println("1. 本工具仅供个人学习、研究与技术交流使用，严禁用于任何商业用途或非法用途。")
	fmt.Println("2. 使用本工具可能违反相关服务条款，由此产生的一切后果由使用者自行承担。")
	fmt.Println("3. 作者不对使用本工具造成的任何直接或间接损失负责，亦不提供任何形式的担保。")
	fmt.Println("4. 请在下载后 24 小时内删除本工具，使用即表示您已阅读并同意本声明。")
	fmt.Println("==================================================")
	fmt.Println()
	fmt.Println("本工具只接管 pan.baidu.com（hosts + 本地 80/443），不改系统代理。")
	fmt.Println("需要 root 权限；请确认客户端代理设置为“不使用代理”。")
	fmt.Println()
}

func main() {
	banner()
	if os.Geteuid() != 0 {
		fmt.Println("请使用 sudo 运行，例如：sudo ./fuck_baidunetdisk")
		return
	}

	seconds := flag.Int("seconds", 0, "提速时长（秒），不填写则运行时提示输入")
	restore := flag.Bool("restore", false, "恢复 hosts 并重启客户端后退出")
	flag.Parse()

	if *restore {
		restoreAll()
		return
	}

	duration := *seconds
	if duration <= 0 {
		duration = promptSeconds()
	}

	a, err := newApp(duration)
	if err != nil {
		fmt.Println("初始化失败：", err)
		pause()
		return
	}
	if err := a.run(); err != nil {
		fmt.Println("错误：", err)
		pause()
	}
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

func newApp(duration int) (*app, error) {
	a := &app{}
	a.duration.Store(int64(duration))
	a.hostsPath = "/etc/hosts"
	a.hostsBackup = "/etc/hosts.fuck_baidunetdisk.bak"

	caCert, caKey, caPEM, err := ensureCA()
	if err != nil {
		return nil, err
	}
	a.caCert, a.caKey, a.caPEM = caCert, caKey, caPEM

	leaf, err := makeLeafCert(caCert, caKey)
	if err != nil {
		return nil, err
	}
	a.leaf = leaf

	client, err := findClient()
	if err != nil {
		return nil, err
	}
	a.client = client
	a.user = invokingUser()

	ips, err := resolvePanIPs(a.hostsPath)
	if err != nil {
		return nil, fmt.Errorf("解析 pan.baidu.com 失败：%w", err)
	}
	a.realIPs = ips

	a.transport = &http.Transport{
		Proxy:                 nil,
		DialContext:           a.dialUpstream,
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          128,
		MaxIdleConnsPerHost:   32,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
	return a, nil
}

func (a *app) logf(format string, args ...any) {
	fmt.Printf("%s [网盘提速] %s\n", time.Now().Format("15:04:05"), fmt.Sprintf(format, args...))
}

func (a *app) run() error {
	if err := a.startServers(); err != nil {
		return err
	}

	stopClient(a.client)

	if err := writeHosts(a.hostsPath, a.hostsBackup); err != nil {
		a.closeServers()
		_ = startClient(a.client, a.user)
		return fmt.Errorf("写入 /etc/hosts 失败：%w", err)
	}
	flushDNS()

	if err := platformInstallCA(a.caPEM, a.client); err != nil {
		a.closeServers()
		restoreHosts(a.hostsPath)
		flushDNS()
		_ = startClient(a.client, a.user)
		return fmt.Errorf("安装 CA 失败：%w", err)
	}
	a.logf("CA 已安装，系统与客户端已更新信任")

	if err := startClient(a.client, a.user); err != nil {
		a.closeServers()
		restoreHosts(a.hostsPath)
		flushDNS()
		return fmt.Errorf("启动客户端失败：%w", err)
	}
	a.logf("已重启客户端（hosts 已接管 pan.baidu.com）")

	fmt.Println()
	fmt.Printf("已接管 pan.baidu.com，提速时长 %d 秒。\n", a.duration.Load())
	fmt.Println("请在百度网盘中点击提速入口，然后使用提速券。")
	fmt.Println("请确认客户端设置 → 代理设置 为“不使用代理”。")

	a.consoleLoop()
	a.cleanup()
	return nil
}

func (a *app) consoleLoop() {
	fmt.Println("输入新的提速秒数并按回车可更新时长，将在下一张提速券生效。")
	fmt.Println("直接按回车（空行）停止：将恢复 hosts 并重启客户端。")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	input := make(chan string)
	go func() {
		for {
			line, err := stdinReader.ReadString('\n')
			if err != nil {
				close(input)
				return
			}
			input <- line
		}
	}()
	for {
		select {
		case <-sig:
			return
		case line, ok := <-input:
			if !ok {
				<-sig
				return
			}
			line = strings.TrimSpace(line)
			if line == "" {
				return
			}
			v, err := strconv.Atoi(line)
			if err != nil || v <= 0 {
				fmt.Println("输入无效。请输入整数秒数，或直接按回车停止。")
				continue
			}
			a.duration.Store(int64(v))
			fmt.Printf("提速时长已更新为 %d 秒，将在下一张提速券生效。\n", v)
		}
	}
}

func (a *app) cleanup() {
	a.shutOnce.Do(func() {
		a.logf("正在停止")
		a.closeServers()
		restoreHosts(a.hostsPath)
		flushDNS()
		stopClient(a.client)
		if err := startClient(a.client, a.user); err != nil {
			fmt.Println("重新启动客户端失败：", err)
		}
		fmt.Println("已停止：hosts 已恢复，客户端已重启为直连。")
	})
}

func restoreAll() {
	if err := restoreHosts("/etc/hosts"); err != nil {
		fmt.Println("恢复 hosts 失败：", err)
	}
	flushDNS()
	c, err := findClient()
	if err != nil {
		fmt.Println("未找到客户端：", err)
		return
	}
	stopClient(c)
	if err := startClient(c, invokingUser()); err != nil {
		fmt.Println("启动客户端失败：", err)
		return
	}
	fmt.Println("已恢复 hosts，客户端已重启。")
}

func invokingUser() string {
	if u := os.Getenv("SUDO_USER"); u != "" {
		return u
	}
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return "root"
}

func (a *app) startServers() error {
	handler := http.HandlerFunc(a.handle)

	httpSrv := &http.Server{Handler: handler}
	ln80, err := net.Listen("tcp", "127.0.0.1:80")
	if err != nil {
		return fmt.Errorf("监听 127.0.0.1:80 失败（需要 root，或端口被占用）：%w", err)
	}
	a.servers = append(a.servers, httpSrv)
	a.listeners = append(a.listeners, ln80)
	go httpSrv.Serve(ln80)

	tlsCfg := &tls.Config{
		Certificates: []tls.Certificate{a.leaf},
		MinVersion:   tls.VersionTLS12,
		NextProtos:   []string{"h2", "http/1.1"},
	}
	httpsSrv := &http.Server{Handler: handler, TLSConfig: tlsCfg}
	if err := http2.ConfigureServer(httpsSrv, &http2.Server{}); err != nil {
		a.closeServers()
		return fmt.Errorf("配置 HTTP/2 失败：%w", err)
	}
	ln443, err := net.Listen("tcp", "127.0.0.1:443")
	if err != nil {
		a.closeServers()
		return fmt.Errorf("监听 127.0.0.1:443 失败（需要 root，或端口被占用）：%w", err)
	}
	a.servers = append(a.servers, httpsSrv)
	a.listeners = append(a.listeners, ln443)
	go httpsSrv.Serve(tls.NewListener(ln443, tlsCfg))

	if ln6, err := net.Listen("tcp", "[::1]:80"); err == nil {
		srv6 := &http.Server{Handler: handler}
		a.servers = append(a.servers, srv6)
		a.listeners = append(a.listeners, ln6)
		go srv6.Serve(ln6)
	}
	if ln6, err := net.Listen("tcp", "[::1]:443"); err == nil {
		srv6 := &http.Server{Handler: handler, TLSConfig: tlsCfg}
		if http2.ConfigureServer(srv6, &http2.Server{}) == nil {
			a.servers = append(a.servers, srv6)
			a.listeners = append(a.listeners, ln6)
			go srv6.Serve(tls.NewListener(ln6, tlsCfg))
		} else {
			ln6.Close()
		}
	}

	a.logf("本地 80/443 已启动，真实上游 IP：%s", strings.Join(a.realIPs, ", "))
	return nil
}

func (a *app) closeServers() {
	for _, srv := range a.servers {
		srv.Close()
	}
	for _, ln := range a.listeners {
		ln.Close()
	}
	a.servers = nil
	a.listeners = nil
}

func (a *app) handle(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Upgrade") != "" {
		hj, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "不支持协议升级", http.StatusInternalServerError)
			return
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			return
		}
		a.handleUpgrade(conn, r)
		return
	}

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	r.URL.Scheme = scheme
	r.URL.Host = clientHost
	if r.Host == "" {
		r.Host = clientHost
	}

	resp, err := a.doRequest(r)
	if err != nil {
		a.logf("%s %s 请求失败：%v", r.Method, r.URL.RequestURI(), err)
		http.Error(w, "代理错误："+err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func (a *app) handleUpgrade(conn net.Conn, req *http.Request) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	var upstream net.Conn
	var lastErr error
	for _, ip := range a.realIPs {
		c, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(ip, "443"), &tls.Config{ServerName: clientHost, MinVersion: tls.VersionTLS12})
		if err == nil {
			upstream = c
			break
		}
		lastErr = err
	}
	if upstream == nil {
		a.logf("协议升级连接失败：%v", lastErr)
		writeProxyError(conn, http.StatusBadGateway, lastErr)
		return
	}
	defer upstream.Close()

	req.RequestURI = ""
	req.URL.Scheme = ""
	req.URL.Host = ""
	req.Host = clientHost
	if err := req.Write(upstream); err != nil {
		a.logf("协议升级请求写入失败：%v", err)
		return
	}

	br := bufio.NewReader(upstream)
	resp, err := http.ReadResponse(br, req)
	if err != nil {
		a.logf("协议升级响应读取失败：%v", err)
		return
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		resp.Write(conn)
		return
	}
	if _, err := fmt.Fprintf(conn, "%s %s\r\n", resp.Proto, resp.Status); err != nil {
		return
	}
	if err := resp.Header.Write(conn); err != nil {
		return
	}
	if _, err := io.WriteString(conn, "\r\n"); err != nil {
		return
	}
	done := make(chan struct{}, 1)
	go func() {
		io.Copy(upstream, conn)
		upstream.Close()
		done <- struct{}{}
	}()
	io.Copy(conn, br)
	<-done
}

func writeProxyError(conn net.Conn, status int, err error) {
	if err == nil {
		err = errors.New("未知错误")
	}
	body := fmt.Sprintf("代理错误：%v", err)
	fmt.Fprintf(conn, "HTTP/1.1 %d %s\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: %d\r\n\r\n%s",
		status, http.StatusText(status), len(body), body)
}

func (a *app) dialUpstream(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err == nil && strings.EqualFold(host, clientHost) {
		dialer := &net.Dialer{Timeout: 10 * time.Second}
		var lastErr error
		for _, ip := range a.realIPs {
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip, port))
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		if lastErr == nil {
			lastErr = errors.New("没有可用的上游 IP")
		}
		return nil, lastErr
	}
	return (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, network, addr)
}

func (a *app) doRequest(req *http.Request) (*http.Response, error) {
	target := rewriteTarget(req)
	out := req.Clone(req.Context())
	out.RequestURI = ""
	out.Header.Del("Proxy-Connection")
	out.Host = clientHost
	if target != "" {
		out.Header.Del("Accept-Encoding")
	}
	a.logf("请求 %s %s%s", out.Method, out.URL.Hostname(), out.URL.RequestURI())

	resp, err := a.transport.RoundTrip(out)
	if err != nil {
		return nil, err
	}
	a.logf("响应 %s %s -> %d", out.Method, out.URL.RequestURI(), resp.StatusCode)
	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		a.logf("错误响应 %d：%s", resp.StatusCode, string(errBody))
		resp.Body = io.NopCloser(bytes.NewReader(errBody))
		resp.ContentLength = int64(len(errBody))
		resp.Header.Set("Content-Length", strconv.Itoa(len(errBody)))
	}
	if target == "" {
		return resp, nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxRewriteBody+1))
	resp.Body.Close()
	if err != nil {
		return nil, err
	}
	if len(body) > maxRewriteBody {
		return nil, errors.New("响应体过大，无法重写")
	}
	if ce := resp.Header.Get("Content-Encoding"); ce != "" && !resp.Uncompressed && !strings.EqualFold(ce, "identity") {
		resp.Body = io.NopCloser(bytes.NewReader(body))
		a.logf("跳过重写：意外的内容编码 %q", ce)
		return resp, nil
	}

	switch target {
	case "guide":
		body = rewriteGuide(body)
		a.logf("已重写提速引导响应")
	case "consume":
		body = a.consumeBody()
		resp.StatusCode = http.StatusOK
		resp.Status = "200 OK"
		a.logf("已重写消费响应，提速时长 %d 秒", a.duration.Load())
	}

	resp.Header.Del("Content-Encoding")
	resp.Header.Del("Content-MD5")
	resp.Header.Set("Content-Type", "application/json; charset=UTF-8")
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	resp.ContentLength = int64(len(body))
	resp.TransferEncoding = nil
	resp.Uncompressed = false
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, nil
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

func rewriteTarget(req *http.Request) string {
	host := req.URL.Hostname()
	if host == "" {
		host = req.Host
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

func (a *app) consumeBody() []byte {
	token := make([]byte, 32)
	rand.Read(token)
	obj := map[string]any{
		"error_code": 0,
		"error_msg":  "",
		"request_id": 0,
		"sub_code":   0,
		"speed_ret": map[string]any{
			"timestamp": time.Now().Unix(),
			"duration":  int(a.duration.Load()),
			"token":     hex.EncodeToString(token),
		},
	}
	data, _ := json.Marshal(obj)
	return data
}

func writeHosts(path, backup string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
		_ = os.WriteFile(backup, data, 0o644)
	}
	var out []string
	skip := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == hostsMarkerBegin {
			skip = true
			continue
		}
		if trimmed == hostsMarkerEnd {
			skip = false
			continue
		}
		if !skip {
			out = append(out, line)
		}
	}
	text := hostsMarkerBegin + "\n"
	text += "127.0.0.1 " + clientHost + "\n"
	text += "::1 " + clientHost + "\n"
	text += hostsMarkerEnd + "\n\n"
	text += strings.TrimRight(strings.Join(out, "\n"), "\n")
	text += "\n"
	return os.WriteFile(path, []byte(text), 0o644)
}

func restoreHosts(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var out []string
	skip := false
	changed := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == hostsMarkerBegin {
			skip = true
			changed = true
			continue
		}
		if trimmed == hostsMarkerEnd {
			skip = false
			continue
		}
		if !skip {
			out = append(out, line)
		}
	}
	if !changed {
		return nil
	}
	text := strings.TrimRight(strings.Join(out, "\n"), "\n")
	if text != "" {
		text += "\n"
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

func resolvePanIPs(hostsPath string) ([]string, error) {
	if err := restoreHosts(hostsPath); err != nil {
		// 忽略：hosts 可能没有 marker
	}
	flushDNS()
	ips, err := net.LookupHost(clientHost)
	if err == nil {
		if filtered := filterIPs(ips); len(filtered) > 0 {
			return filtered, nil
		}
	}

	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialer := &net.Dialer{Timeout: 5 * time.Second}
			var lastErr error
			for _, server := range []string{"223.5.5.5:53", "8.8.8.8:53", "1.1.1.1:53"} {
				conn, err := dialer.DialContext(ctx, "udp", server)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}
	ips, err = resolver.LookupHost(context.Background(), clientHost)
	if err != nil {
		return nil, err
	}
	filtered := filterIPs(ips)
	if len(filtered) == 0 {
		return nil, errors.New("DNS 只返回了回环地址")
	}
	return filtered, nil
}

func filterIPs(ips []string) []string {
	var out []string
	for _, ip := range ips {
		if ip == "127.0.0.1" || ip == "::1" {
			continue
		}
		out = append(out, ip)
	}
	return out
}

func appDir() string {
	home := os.Getenv("HOME")
	if home == "" {
		home = "."
	}
	return filepath.Join(home, ".fuck_baidunetdisk")
}

func ensureCA() (*x509.Certificate, crypto.Signer, []byte, error) {
	path := filepath.Join(appDir(), "ca.pem")
	if data, err := os.ReadFile(path); err == nil {
		if cert, key, err := parseCA(data); err == nil {
			return cert, key, pemEncodeCert(cert.Raw), nil
		}
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, nil, err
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
		return nil, nil, nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, nil, nil, err
	}
	pemData := pemEncodeCA(der, key)
	os.MkdirAll(appDir(), 0o755)
	if err := os.WriteFile(path, pemData, 0o600); err != nil {
		return nil, nil, nil, err
	}
	return cert, key, pemEncodeCert(der), nil
}

func pemEncodeCA(der []byte, key crypto.Signer) []byte {
	var buf bytes.Buffer
	pem.Encode(&buf, &pem.Block{Type: "CERTIFICATE", Bytes: der})
	switch k := key.(type) {
	case *ecdsa.PrivateKey:
		keyDER, _ := x509.MarshalECPrivateKey(k)
		pem.Encode(&buf, &pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	default:
		keyDER, _ := x509.MarshalPKCS8PrivateKey(k)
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
	return tls.X509KeyPair(pemEncodeCert(der), pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))
}

func appendCACert(path string, caPEM []byte) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	marker := strings.TrimSpace(string(caPEM))
	if strings.Contains(string(data), marker) {
		return nil
	}
	bak := path + ".speedup-backup"
	if _, err := os.Stat(bak); errors.Is(err, os.ErrNotExist) {
		_ = os.WriteFile(bak, data, 0o644)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString("\n" + marker + "\n")
	return err
}
