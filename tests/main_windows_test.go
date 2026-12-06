//go:build windows

package tests

import (
	"bufio"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fuck_baidunetdisk/internal/app"
	"fuck_baidunetdisk/internal/filetxn"
	"fuck_baidunetdisk/internal/opstate"
)

func TestResolveClientManual(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", filepath.Join(dir, "appdata"))
	t.Setenv("LOCALAPPDATA", filepath.Join(dir, "localappdata"))
	t.Setenv("ProgramFiles", filepath.Join(dir, "pf"))
	t.Setenv("ProgramFiles(x86)", filepath.Join(dir, "pfx86"))
	t.Setenv("ProgramW6432", filepath.Join(dir, "pf64"))

	old := app.StdinReader
	defer func() { app.StdinReader = old }()
	app.StdinReader = bufio.NewReader(strings.NewReader("2\n"))

	target, err := app.ResolveClient()
	if err != nil {
		t.Fatal(err)
	}
	if target.AutoLaunch {
		t.Fatal("manual mode should not auto launch")
	}
	if target.Ini == "" {
		t.Fatal("ini path is empty")
	}
}

func TestResolveClientInputPath(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "BaiduNetdisk")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(root, "BaiduNetdisk.exe")
	if err := os.WriteFile(exe, []byte("test"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPDATA", filepath.Join(dir, "appdata"))
	t.Setenv("LOCALAPPDATA", filepath.Join(dir, "localappdata"))
	t.Setenv("ProgramFiles", filepath.Join(dir, "pf"))
	t.Setenv("ProgramFiles(x86)", filepath.Join(dir, "pfx86"))
	t.Setenv("ProgramW6432", filepath.Join(dir, "pf64"))

	old := app.StdinReader
	defer func() { app.StdinReader = old }()
	app.StdinReader = bufio.NewReader(strings.NewReader("1\n\"" + root + "\"\n"))

	target, err := app.ResolveClient()
	if err != nil {
		t.Fatal(err)
	}
	if !target.AutoLaunch {
		t.Fatal("expected auto launch")
	}
	if !strings.EqualFold(target.Exe, exe) {
		t.Fatalf("unexpected exe: %s", target.Exe)
	}
}

func TestCleanInputPath(t *testing.T) {
	t.Setenv("APPDATA", `C:\Users\tester\AppData\Roaming`)
	got := app.CleanInputPath("  \"%APPDATA%\\baidu\\BaiduNetdisk\"  ")
	want := `C:\Users\tester\AppData\Roaming\baidu\BaiduNetdisk`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExitCodeFor(t *testing.T) {
	if got := app.ExitCodeFor(nil); got != app.ExitOK {
		t.Fatalf("nil = %d", got)
	}
	if got := app.ExitCodeFor(errors.New("boom")); got != app.ExitFailure {
		t.Fatalf("generic = %d", got)
	}
	if got := app.ExitCodeFor(&app.RestoreError{ConfigErr: errors.New("x")}); got != app.ExitIncomplete {
		t.Fatalf("config = %d", got)
	}
	if got := app.ExitCodeFor(&app.RestoreError{RestartErr: errors.New("x")}); got != app.ExitRestartFailed {
		t.Fatalf("restart = %d", got)
	}
}

func TestHostsBlockRoundTrip(t *testing.T) {
	original := "127.0.0.1 localhost\n10.0.0.1 example\n"
	built, err := app.BuildHostsContent(original)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(built, app.HostsMarkerBegin) || !strings.Contains(built, app.HostsMarkerEnd) {
		t.Fatalf("markers missing: %s", built)
	}
	rest, changed, err := app.StripHostsBlock(built)
	if err != nil || !changed {
		t.Fatalf("strip: changed=%v err=%v", changed, err)
	}
	if !strings.Contains(rest, "127.0.0.1 localhost") || !strings.Contains(rest, "10.0.0.1 example") {
		t.Fatalf("user content lost: %s", rest)
	}
}

func TestHostsDamagedMarkers(t *testing.T) {
	cases := []string{
		app.HostsMarkerBegin + "\nfoo\n",
		app.HostsMarkerEnd + "\nfoo\n",
		app.HostsMarkerEnd + "\nfoo\n" + app.HostsMarkerBegin + "\n",
		app.HostsMarkerBegin + "\n" + app.HostsMarkerBegin + "\n" + app.HostsMarkerEnd + "\n",
	}
	for _, input := range cases {
		if _, _, err := app.StripHostsBlock(input); err == nil {
			t.Fatalf("expected error for %q", input)
		}
		if _, err := app.BuildHostsContent(input); err == nil {
			t.Fatalf("expected build error for %q", input)
		}
	}
}

func TestRewriteTarget(t *testing.T) {
	cases := []struct {
		url  string
		want string
	}{
		{"https://pan.baidu.com/rest/2.0/membership/product?method=strategyguideconfig&sid=22", "guide"},
		{"https://pan.baidu.com/rest/2.0/membership/privilege?method=consume&type=1", "consume"},
		{"https://pan.baidu.com/rest/2.0/membership/priviledge?method=consume&type=1", "consume"},
		{"https://pan.baidu.com/rest/2.0/membership/privilege?method=consume&type=28", ""},
		{"https://pan.baidu.com/rest/2.0/membership/priviledge?method=consume&type=28", ""},
		{"https://pan.baidu.com/rest/2.0/membership/privilege?method=query&type=28&status=0%2C1", ""},
		{"https://pan.baidu.com/rest/2.0/membership/product?method=other&sid=22", ""},
		{"https://example.com/rest/2.0/membership/product?method=strategyguideconfig&sid=22", ""},
	}
	for _, c := range cases {
		req, err := http.NewRequest(http.MethodGet, c.url, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := app.RewriteTarget(req); got != c.want {
			t.Fatalf("app.RewriteTarget(%s) = %q, want %q", c.url, got, c.want)
		}
	}
}

func TestLoggingBodyPreservesBytes(t *testing.T) {
	payload := strings.Repeat("error-body-", 1000)
	body := app.NewLoggingBody(io.NopCloser(strings.NewReader(payload)), http.StatusInternalServerError)
	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != payload {
		t.Fatalf("body changed: got %d bytes want %d", len(got), len(payload))
	}
}

func TestWindowsLock(t *testing.T) {
	key := "test-lock-" + t.Name()
	first, err := app.AcquireLock(key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.AcquireLock(key); !errors.Is(err, app.ErrLocked) {
		t.Fatalf("second acquire = %v, want app.ErrLocked", err)
	}
	if err := first.Release(); err != nil {
		t.Fatal(err)
	}
	third, err := app.AcquireLock(key)
	if err != nil {
		t.Fatalf("re-acquire after release: %v", err)
	}
	third.Release()
}

func TestRestoreOperationConfig(t *testing.T) {
	dir := t.TempDir()
	ini := filepath.Join(dir, "ProxySetting.ini")
	originalIni := []byte("original-proxy-config")
	if err := os.WriteFile(ini, originalIni, 0o644); err != nil {
		t.Fatal(err)
	}
	iniSnap, err := filetxn.Take(ini)
	if err != nil {
		t.Fatal(err)
	}
	iniBackup := ini + ".speedup-backup"
	if err := iniSnap.WriteBackup(iniBackup); err != nil {
		t.Fatal(err)
	}

	cert := filepath.Join(dir, "cacert.pem")
	originalCert := []byte("user-cert-data\n")
	if err := os.WriteFile(cert, originalCert, 0o644); err != nil {
		t.Fatal(err)
	}
	certSnap, err := filetxn.Take(cert)
	if err != nil {
		t.Fatal(err)
	}
	certBackup := cert + ".speedup-backup"
	if err := certSnap.WriteBackup(certBackup); err != nil {
		t.Fatal(err)
	}
	block := "\r\nCA-BLOCK\r\n"
	if _, err := filetxn.AppendBlock(cert, block); err != nil {
		t.Fatal(err)
	}

	op := &opstate.Operation{
		Platform: "windows",
		Files: []opstate.FileRecord{
			{Path: ini, Existed: true, Mode: uint32(iniSnap.Mode), SHA256: iniSnap.SHA256, Backup: iniBackup, Modified: true},
			{Path: cert, Existed: true, Mode: uint32(certSnap.Mode), SHA256: certSnap.SHA256, Backup: certBackup, Block: block, Modified: true},
		},
	}
	path := filepath.Join(dir, "operation.json")
	store, err := opstate.Begin(path, op)
	if err != nil {
		t.Fatal(err)
	}
	if err := filetxn.AtomicReplace(ini, []byte("proxy-config"), 0o644, -1, -1); err != nil {
		t.Fatal(err)
	}

	if err := app.RestoreOperationConfig(op); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(ini)
	if string(got) != string(originalIni) {
		t.Fatalf("ini not restored: %q", got)
	}
	got, _ = os.ReadFile(cert)
	if string(got) != string(originalCert) {
		t.Fatalf("cert block not removed: %q", got)
	}
	if loaded, err := opstate.Load(path); err != nil || loaded == nil {
		t.Fatalf("journal should be retained until explicitly removed: %v %v", loaded, err)
	}
	store.Remove()
}
