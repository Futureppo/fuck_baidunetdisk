//go:build windows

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
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/net/http2"
)

const (
	clientHost       = "pan.baidu.com"
	defaultSeconds   = 600
	appDirName       = "fuck_baidunetdisk"
	maxRewriteBody   = 8 << 20
	guideFakeID      = "9000000001"
	guideFakeEndTime = 1893456000
)

var version = "dev"

var errUserCancel = errors.New("用户取消")

var stdinReader = bufio.NewReader(os.Stdin)

type app struct {
	duration   atomic.Int64
	caCert     *x509.Certificate
	caKey      crypto.Signer
	caPEM      []byte
	trusted    bool
	leaf       tls.Certificate
	transport  *http.Transport
	shutOnce   sync.Once
	ln         net.Listener
	iniPath    string
	iniBackup  string
	autoLaunch bool
	configured bool
}

type clientTarget struct {
	root       string
	exe        string
	users      string
	ini        string
	autoLaunch bool
}

type clientState struct {
	Exe        string `json:"exe"`
	Root       string `json:"root"`
	Ini        string `json:"ini"`
	Backup     string `json:"backup"`
	AutoLaunch bool   `json:"auto_launch"`
}

func banner() {
	fmt.Printf("fuck_baidunetdisk %s - 百度网盘无限加速下载券工具\n", version)
	fmt.Println("作者：Futureppo | GitHub：https://github.com/Futureppo")
	fmt.Println()
	fmt.Println("==================== 免责声明 ====================")
	fmt.Println("1. 本工具仅供个人学习、研究与技术交流使用，严禁用于任何商业用途或非法用途。")
	fmt.Println("2. 使用本工具可能违反相关服务条款，由此产生的一切后果由使用者自行承担。")
	fmt.Println("3. 作者不对使用本工具造成的任何直接或间接损失负责，亦不提供任何形式的担保。")
	fmt.Println("4. 请在下载后 24 小时内删除本工具，使用即表示您已阅读并同意本声明。")
	fmt.Println("==================================================")
	fmt.Println()
}

var (
	kernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleCtrlHandler = kernel32.NewProc("SetConsoleCtrlHandler")
	procSetConsoleOutputCP    = kernel32.NewProc("SetConsoleOutputCP")
	procSetConsoleCP          = kernel32.NewProc("SetConsoleCP")
	appShutdownFunc           func()
	consoleCtrlHandler        = syscall.NewCallback(func(ctrlType uintptr) uintptr {
		switch ctrlType {
		case 2, 5, 6:
			if appShutdownFunc != nil {
				appShutdownFunc()
			}
			time.Sleep(300 * time.Millisecond)
			return 1
		}
		return 0
	})
)

func installConsoleCloseHandler(fn func()) {
	appShutdownFunc = fn
	procSetConsoleCtrlHandler.Call(consoleCtrlHandler, 1)
}

func setupConsole() {
	procSetConsoleOutputCP.Call(65001)
	procSetConsoleCP.Call(65001)
}

func main() {
	setupConsole()
	banner()

	seconds := flag.Int("seconds", 0, "提速时长（秒），不填写则运行时提示输入")
	restore := flag.Bool("restore", false, "恢复客户端代理配置后退出")
	flag.Usage = func() {
		fmt.Println("用法：fuck_baidunetdisk [参数]")
		fmt.Println("参数：")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *restore {
		if err := restoreClient(); err != nil {
			fmt.Println("恢复失败：", err)
		} else {
			fmt.Println("已恢复。")
		}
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
		if errors.Is(err, errUserCancel) {
			fmt.Println("已取消。")
			return
		}
		a.logf("错误：%v", err)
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

	caCert, caKey, caPEM, trusted, err := ensureCA()
	if err != nil {
		return nil, err
	}
	a.caCert, a.caKey, a.caPEM = caCert, caKey, caPEM
	a.trusted = trusted

	leaf, err := makeLeafCert(caCert, caKey)
	if err != nil {
		return nil, err
	}
	a.leaf = leaf

	a.transport = &http.Transport{
		Proxy:                 nil,
		DialContext:           (&net.Dialer{Timeout: 15 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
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
	target, err := resolveClient()
	if err != nil {
		return err
	}

	if !a.trusted {
		fmt.Println("本地 CA 证书尚未受信任。")
		fmt.Println("正在将其安装到当前用户的证书存储区。")
		fmt.Println("如果出现 Windows 安全警告，请点击“是”继续。")
		if err := trustInUserRoot(a.caCert.Raw); err != nil {
			return fmt.Errorf("将 CA 证书安装到证书存储区失败：%w", err)
		}
		a.trusted = true
	}
	a.logf("CA 证书已就绪，提速时长 %d 秒", a.duration.Load())
	a.logf("作者：Futureppo | 本工具仅供个人学习研究使用，使用风险与后果由使用者自行承担")

	root, exe, users, ini := target.root, target.exe, target.users, target.ini

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("监听端口失败：%w", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	go a.serve(ln)
	a.logf("代理已启动，正在监听 127.0.0.1:%d", port)

	backup := ini + ".speedup-backup"
	if _, err := os.Stat(backup); errors.Is(err, os.ErrNotExist) {
		if data, err := os.ReadFile(ini); err == nil {
			os.WriteFile(backup, data, 0o644)
		}
	}

	if target.autoLaunch {
		killClient()
	}
	if err := os.MkdirAll(users, 0o755); err != nil {
		ln.Close()
		return err
	}
	if err := writeProxyIni(ini, port); err != nil {
		ln.Close()
		return err
	}
	appendCACerts(root, a.caPEM)
	a.logf("客户端代理配置完成（127.0.0.1:%d）", port)

	a.ln = ln
	a.iniPath = ini
	a.iniBackup = backup
	a.autoLaunch = target.autoLaunch
	a.configured = true
	if err := saveClientState(target, backup); err != nil {
		a.logf("保存客户端状态失败：%v", err)
	}

	if target.autoLaunch {
		if err := startClient(exe, root); err != nil {
			restoreProxyIni(ini, backup)
			clearClientState()
			a.configured = false
			ln.Close()
			return fmt.Errorf("启动客户端失败：%w", err)
		}
		a.logf("客户端已重新启动")
	} else {
		fmt.Println("请手动启动百度网盘客户端。如果客户端已经在运行，请完全退出后重新打开，使代理配置生效。")
	}

	installConsoleCloseHandler(a.shutdown)

	fmt.Println()
	fmt.Printf("代理运行中：127.0.0.1:%d，提速时长 %d 秒。\n", port, a.duration.Load())
	fmt.Println("请在百度网盘中点击提速入口，然后使用提速券。")
	a.consoleLoop()
	a.shutdown()
	return nil
}

func (a *app) consoleLoop() {
	fmt.Println("输入新的提速秒数并按回车可更新时长，将在下一张提速券生效。")
	fmt.Println("直接按回车（空行）停止：将恢复代理配置。")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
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

func (a *app) shutdown() {
	a.shutOnce.Do(func() {
		a.logf("正在停止")
		if a.ln != nil {
			a.ln.Close()
		}
		if a.configured {
			if a.autoLaunch {
				killClient()
			}
			restoreProxyIni(a.iniPath, a.iniBackup)
			clearClientState()
			if a.autoLaunch {
				fmt.Println("已停止。客户端代理配置已恢复，百度网盘已关闭。")
			} else {
				fmt.Println("已停止。客户端代理配置已恢复，请手动退出并重新启动百度网盘。")
			}
		}
	})
}

func appDir() string {
	return filepath.Join(os.Getenv("LOCALAPPDATA"), appDirName)
}

func defaultClientRoot() string {
	return filepath.Join(os.Getenv("APPDATA"), "baidu", "BaiduNetdisk")
}

func clientPaths() (root, exe, users, ini string) {
	root = defaultClientRoot()
	exe = filepath.Join(root, "BaiduNetdisk.exe")
	users = filepath.Join(root, "users")
	ini = filepath.Join(users, "ProxySetting.ini")
	return
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func clientCandidates() []string {
	candidates := []string{filepath.Join(defaultClientRoot(), "BaiduNetdisk.exe")}
	for _, key := range []string{"LOCALAPPDATA", "ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		base := os.Getenv(key)
		if base == "" {
			continue
		}
		candidates = append(candidates,
			filepath.Join(base, "baidu", "BaiduNetdisk", "BaiduNetdisk.exe"),
			filepath.Join(base, "Baidu", "BaiduNetdisk", "BaiduNetdisk.exe"),
			filepath.Join(base, "BaiduNetdisk", "BaiduNetdisk.exe"),
			filepath.Join(base, "Programs", "BaiduNetdisk", "BaiduNetdisk.exe"),
		)
	}
	return candidates
}

func newClientTarget(exe string) clientTarget {
	root := filepath.Dir(exe)
	_, _, users, ini := clientPaths()
	localUsers := filepath.Join(root, "users")
	localIni := filepath.Join(localUsers, "ProxySetting.ini")
	if fileExists(localIni) {
		users = localUsers
		ini = localIni
	}
	return clientTarget{root: root, exe: exe, users: users, ini: ini, autoLaunch: true}
}

func cleanInputPath(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, "\"")
	if value == "" {
		return ""
	}
	for _, key := range []string{"APPDATA", "LOCALAPPDATA", "ProgramFiles", "ProgramFiles(x86)", "ProgramW6432", "USERPROFILE"} {
		value = strings.ReplaceAll(value, "%"+key+"%", os.Getenv(key))
		value = strings.ReplaceAll(value, "%"+strings.ToLower(key)+"%", os.Getenv(key))
	}
	value = os.ExpandEnv(value)
	if strings.HasPrefix(value, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			switch {
			case value == "~":
				value = home
			case strings.HasPrefix(value, "~\\") || strings.HasPrefix(value, "~/"):
				value = filepath.Join(home, value[2:])
			}
		}
	}
	if value == "" {
		return ""
	}
	return filepath.Clean(value)
}

func promptClientExe() (string, error) {
	for {
		fmt.Print("请输入安装目录或 BaiduNetdisk.exe 的完整路径（直接回车返回，输入 q 退出）：")
		line, err := stdinReader.ReadString('\n')
		if err != nil && line == "" {
			return "", err
		}
		line = cleanInputPath(line)
		if line == "" {
			return "", nil
		}
		if strings.EqualFold(line, "q") {
			return "", errUserCancel
		}
		info, err := os.Stat(line)
		if err != nil {
			fmt.Println("路径不存在：", line)
			continue
		}
		exe := line
		if info.IsDir() {
			exe = filepath.Join(line, "BaiduNetdisk.exe")
		}
		if !strings.EqualFold(filepath.Base(exe), "BaiduNetdisk.exe") {
			fmt.Println("请选择 BaiduNetdisk.exe 或其所在目录。")
			continue
		}
		if !fileExists(exe) {
			fmt.Println("该路径下未找到 BaiduNetdisk.exe：", exe)
			continue
		}
		return exe, nil
	}
}

func resolveClient() (clientTarget, error) {
	for _, exe := range clientCandidates() {
		if fileExists(exe) {
			return newClientTarget(exe), nil
		}
	}

	root, exe, users, ini := clientPaths()
	fmt.Println()
	fmt.Println("未在常用位置找到百度网盘客户端。")
	fmt.Println("默认路径：", exe)
	fmt.Println("你可以手动指定安装路径，或自己启动百度网盘。")

	for {
		fmt.Println()
		fmt.Println("请选择：")
		fmt.Println("  1. 输入百度网盘安装目录或 BaiduNetdisk.exe 路径")
		fmt.Println("  2. 我自己启动百度网盘（只配置代理和证书，不自动启动或结束客户端）")
		fmt.Println("  q. 退出")
		fmt.Print("请输入 [1/2/q]，直接回车选择 1：")
		line, err := stdinReader.ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			return clientTarget{}, errUserCancel
		}
		switch strings.ToLower(strings.TrimSpace(line)) {
		case "", "1":
			path, err := promptClientExe()
			if err != nil {
				if errors.Is(err, io.EOF) {
					return clientTarget{}, errUserCancel
				}
				return clientTarget{}, err
			}
			if path == "" {
				continue
			}
			return newClientTarget(path), nil
		case "2":
			return clientTarget{root: root, users: users, ini: ini, autoLaunch: false}, nil
		case "q", "quit", "exit":
			return clientTarget{}, errUserCancel
		default:
			fmt.Println("输入无效，请重新选择。")
		}
	}
}

func killClient() {
	for _, name := range []string{"BaiduNetdisk.exe", "BaiduNetdiskUnite.exe", "baidunetdiskhost.exe"} {
		cmd := exec.Command("taskkill", "/F", "/IM", name)
		cmd.Run()
	}
	time.Sleep(2 * time.Second)
}

func startClient(exe, dir string) error {
	cmd := exec.Command(exe)
	cmd.Dir = dir
	return cmd.Start()
}

func writeProxyIni(path string, port int) error {
	content := fmt.Sprintf("[proxy_setting]\r\nproxy_type=1\r\nproxy_addr=127.0.0.1\r\nproxy_port=%d\r\n", port)
	return os.WriteFile(path, []byte(content), 0o644)
}

func restoreProxyIni(path, backup string) {
	if data, err := os.ReadFile(backup); err == nil {
		os.WriteFile(path, data, 0o644)
		return
	}
	os.WriteFile(path, []byte("[proxy_setting]\r\nproxy_type=0\r\nproxy_addr=\r\nproxy_port=0\r\n"), 0o644)
}

func statePath() string {
	return filepath.Join(appDir(), "client-state.json")
}

func saveClientState(target clientTarget, backup string) error {
	if err := os.MkdirAll(appDir(), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(clientState{
		Exe:        target.exe,
		Root:       target.root,
		Ini:        target.ini,
		Backup:     backup,
		AutoLaunch: target.autoLaunch,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(statePath(), data, 0o600)
}

func loadClientState() (clientState, bool) {
	data, err := os.ReadFile(statePath())
	if err != nil {
		return clientState{}, false
	}
	var st clientState
	if err := json.Unmarshal(data, &st); err != nil || st.Ini == "" {
		return clientState{}, false
	}
	return st, true
}

func clearClientState() {
	os.Remove(statePath())
}

func restoreClient() error {
	st, ok := loadClientState()
	if !ok {
		root, exe, _, ini := clientPaths()
		st = clientState{Exe: exe, Root: root, Ini: ini, Backup: ini + ".speedup-backup"}
	}
	if st.Backup == "" {
		st.Backup = st.Ini + ".speedup-backup"
	}
	if st.Root == "" && st.Exe != "" {
		st.Root = filepath.Dir(st.Exe)
	}

	killClient()
	restoreProxyIni(st.Ini, st.Backup)

	if st.Exe == "" || !fileExists(st.Exe) {
		clearClientState()
		fmt.Println("代理配置已恢复。未找到百度网盘客户端，请手动启动。")
		return nil
	}
	if err := startClient(st.Exe, st.Root); err != nil {
		return fmt.Errorf("启动客户端失败：%w", err)
	}
	clearClientState()
	return nil
}

func appendCACerts(root string, caPEM []byte) {
	marker := strings.TrimSpace(string(caPEM))
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(d.Name(), "cacert.pem") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		if strings.Contains(string(data), marker) {
			return nil
		}
		bak := path + ".speedup-backup"
		if _, err := os.Stat(bak); errors.Is(err, os.ErrNotExist) {
			os.WriteFile(bak, data, 0o644)
		}
		f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			f.WriteString("\r\n" + marker + "\r\n")
			f.Close()
		}
		return nil
	})
}

func ensureCA() (*x509.Certificate, crypto.Signer, []byte, bool, error) {
	path := filepath.Join(appDir(), "ca.pem")
	if data, err := os.ReadFile(path); err == nil {
		if cert, key, err := parseCA(data); err == nil {
			return cert, key, pemEncodeCert(cert.Raw), isTrustedInUserRoot(cert.Raw), nil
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
	os.MkdirAll(appDir(), 0o755)
	if err := os.WriteFile(path, pemData, 0o600); err != nil {
		return nil, nil, nil, false, err
	}
	return cert, key, pemEncodeCert(der), false, nil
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

var (
	crypt32                              = syscall.NewLazyDLL("crypt32.dll")
	procCertOpenStore                    = crypt32.NewProc("CertOpenStore")
	procCertAddEncodedCertificateToStore = crypt32.NewProc("CertAddEncodedCertificateToStore")
	procCertCloseStore                   = crypt32.NewProc("CertCloseStore")
	procCertEnumCertificatesInStore      = crypt32.NewProc("CertEnumCertificatesInStore")
	procCertFreeCertificateContext       = crypt32.NewProc("CertFreeCertificateContext")
)

const (
	certStoreProvSystem        = 10
	certSystemStoreCurrentUser = 0x00010000
	certStoreAddReplace        = 3
	certEncodingType           = 0x00000001 | 0x00010001
)

type certContext struct {
	dwCertEncodingType uint32
	pbCertEncoded      *byte
	cbCertEncoded      uint32
	pCertInfo          uintptr
	hCertStore         uintptr
}

func openUserRootStore() uintptr {
	name, err := syscall.UTF16PtrFromString("ROOT")
	if err != nil {
		return 0
	}
	store, _, _ := procCertOpenStore.Call(certStoreProvSystem, 0, 0, certSystemStoreCurrentUser, uintptr(unsafe.Pointer(name)))
	return store
}

func trustInUserRoot(der []byte) error {
	store := openUserRootStore()
	if store == 0 {
		return errors.New("打开用户证书存储区失败（CertOpenStore）")
	}
	defer procCertCloseStore.Call(store, 0)

	ret, _, callErr := procCertAddEncodedCertificateToStore.Call(
		store,
		certEncodingType,
		uintptr(unsafe.Pointer(&der[0])),
		uintptr(len(der)),
		certStoreAddReplace,
		0,
	)
	if ret == 0 {
		return fmt.Errorf("将证书添加到存储区失败（CertAddEncodedCertificateToStore）：%v", callErr)
	}
	return nil
}

func isTrustedInUserRoot(der []byte) bool {
	store := openUserRootStore()
	if store == 0 {
		return false
	}
	defer procCertCloseStore.Call(store, 0)

	var prev uintptr
	for {
		ctx, _, _ := procCertEnumCertificatesInStore.Call(store, prev)
		if ctx == 0 {
			return false
		}
		cc := (*certContext)(unsafe.Pointer(ctx))
		if cc.pbCertEncoded != nil && cc.cbCertEncoded == uint32(len(der)) &&
			bytes.Equal(unsafe.Slice(cc.pbCertEncoded, cc.cbCertEncoded), der) {
			procCertFreeCertificateContext.Call(ctx)
			return true
		}
		prev = ctx
	}
}

func (a *app) serve(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go a.handleConn(conn)
	}
}

func (a *app) handleConn(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}

	if req.Method == http.MethodConnect {
		host, port, err := net.SplitHostPort(req.Host)
		if err != nil {
			host = req.Host
			port = "443"
		}
		if strings.EqualFold(host, clientHost) && port == "443" {
			if _, err := fmt.Fprint(conn, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
				return
			}
			a.serveMITM(conn)
			return
		}
		a.tunnel(conn, req.Host)
		return
	}

	a.servePlain(conn, br, req)
}

func (a *app) serveMITM(conn net.Conn) {
	tlsConn := tls.Server(conn, &tls.Config{
		Certificates: []tls.Certificate{a.leaf},
		MinVersion:   tls.VersionTLS12,
		NextProtos:   []string{"h2", "http/1.1"},
	})
	if err := tlsConn.Handshake(); err != nil {
		a.logf("TLS 握手失败：%v", err)
		return
	}

	srv := &http.Server{Handler: http.HandlerFunc(a.handleMITM)}
	if err := http2.ConfigureServer(srv, &http2.Server{}); err != nil {
		a.logf("HTTP/2 配置失败：%v", err)
		tlsConn.Close()
		return
	}
	tracked := &trackedConn{Conn: tlsConn, done: make(chan struct{})}
	srv.Serve(&oneConnListener{conn: tracked})
	<-tracked.done
}

type trackedConn struct {
	net.Conn
	done chan struct{}
	once sync.Once
}

func (c *trackedConn) Close() error {
	c.once.Do(func() { close(c.done) })
	return c.Conn.Close()
}

type oneConnListener struct {
	conn net.Conn
	used bool
}

func (l *oneConnListener) Accept() (net.Conn, error) {
	if l.used {
		return nil, io.EOF
	}
	l.used = true
	return l.conn, nil
}

func (l *oneConnListener) Close() error { return nil }

func (l *oneConnListener) Addr() net.Addr { return l.conn.LocalAddr() }

func (a *app) handleMITM(w http.ResponseWriter, r *http.Request) {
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

	r.URL.Scheme = "https"
	r.URL.Host = clientHost
	resp, err := a.doRequest(r, true)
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

func (a *app) servePlain(conn net.Conn, br *bufio.Reader, req *http.Request) {
	for {
		resp, err := a.doRequest(req, false)
		if err != nil {
			a.logf("%s %s 请求失败：%v", req.Method, req.URL.RequestURI(), err)
			writeProxyError(conn, http.StatusBadGateway, err)
			return
		}
		if err := resp.Write(conn); err != nil {
			resp.Body.Close()
			return
		}
		resp.Body.Close()
		if req.Close || resp.Close {
			return
		}
		req, err = http.ReadRequest(br)
		if err != nil {
			return
		}
	}
}

func (a *app) tunnel(conn net.Conn, target string) {
	if !strings.Contains(target, ":") {
		target += ":443"
	}
	upstream, err := net.DialTimeout("tcp", target, 15*time.Second)
	if err != nil {
		writeProxyError(conn, http.StatusBadGateway, err)
		return
	}
	defer upstream.Close()
	if _, err := fmt.Fprint(conn, "HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	go func() {
		io.Copy(upstream, conn)
		upstream.Close()
	}()
	io.Copy(conn, upstream)
}

func (a *app) handleUpgrade(conn net.Conn, req *http.Request) {
	upstream, err := tls.Dial("tcp", clientHost+":443", &tls.Config{ServerName: clientHost, MinVersion: tls.VersionTLS12})
	if err != nil {
		a.logf("协议升级连接失败：%v", err)
		writeProxyError(conn, http.StatusBadGateway, err)
		return
	}
	defer upstream.Close()

	req.RequestURI = ""
	req.URL.Scheme = ""
	req.URL.Host = ""
	if req.Host == "" {
		req.Host = clientHost
	}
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

func (a *app) doRequest(req *http.Request, mitm bool) (*http.Response, error) {
	target := rewriteTarget(req)
	out := req.Clone(req.Context())
	out.RequestURI = ""
	out.Header.Del("Proxy-Connection")
	if mitm {
		out.URL.Scheme = "https"
		out.URL.Host = clientHost
		out.Host = clientHost
	}
	if target != "" {
		out.Header.Del("Accept-Encoding")
	}
	if strings.EqualFold(out.URL.Hostname(), clientHost) || strings.EqualFold(hostOnly(out.Host), clientHost) {
		a.logf("请求 %s %s%s", out.Method, out.URL.Hostname(), out.URL.RequestURI())
	}

	resp, err := a.transport.RoundTrip(out)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(out.URL.Hostname(), clientHost) || strings.EqualFold(hostOnly(out.Host), clientHost) {
		a.logf("响应 %s %s -> %d", out.Method, out.URL.RequestURI(), resp.StatusCode)
	}
	if resp.StatusCode >= 400 && strings.EqualFold(out.URL.Hostname(), clientHost) {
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

func writeProxyError(conn net.Conn, status int, err error) {
	body := fmt.Sprintf("代理错误：%v", err)
	fmt.Fprintf(conn, "HTTP/1.1 %d %s\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: %d\r\n\r\n%s",
		status, http.StatusText(status), len(body), body)
}
