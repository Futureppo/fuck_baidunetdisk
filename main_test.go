//go:build windows

package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveClientManual(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", filepath.Join(dir, "appdata"))
	t.Setenv("LOCALAPPDATA", filepath.Join(dir, "localappdata"))
	t.Setenv("ProgramFiles", filepath.Join(dir, "pf"))
	t.Setenv("ProgramFiles(x86)", filepath.Join(dir, "pfx86"))
	t.Setenv("ProgramW6432", filepath.Join(dir, "pf64"))

	old := stdinReader
	defer func() { stdinReader = old }()
	stdinReader = bufio.NewReader(strings.NewReader("2\n"))

	target, err := resolveClient()
	if err != nil {
		t.Fatal(err)
	}
	if target.autoLaunch {
		t.Fatal("manual mode should not auto launch")
	}
	if target.ini == "" {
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

	old := stdinReader
	defer func() { stdinReader = old }()
	stdinReader = bufio.NewReader(strings.NewReader("1\n\"" + root + "\"\n"))

	target, err := resolveClient()
	if err != nil {
		t.Fatal(err)
	}
	if !target.autoLaunch {
		t.Fatal("expected auto launch")
	}
	if !strings.EqualFold(target.exe, exe) {
		t.Fatalf("unexpected exe: %s", target.exe)
	}
}

func TestCleanInputPath(t *testing.T) {
	t.Setenv("APPDATA", `C:\Users\tester\AppData\Roaming`)
	got := cleanInputPath("  \"%APPDATA%\\baidu\\BaiduNetdisk\"  ")
	want := `C:\Users\tester\AppData\Roaming\baidu\BaiduNetdisk`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
