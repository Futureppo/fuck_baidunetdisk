//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"time"
)

func findClient() (clientInfo, error) {
	root := "/opt/baidunetdisk"
	exe := filepath.Join(root, "baidunetdisk")
	if _, err := os.Stat(exe); err != nil {
		return clientInfo{}, fmt.Errorf("未找到百度网盘客户端：%s", exe)
	}
	return clientInfo{
		Root:      root,
		Exe:       exe,
		Resources: filepath.Join(root, "resources"),
		Name:      "baidunetdisk",
	}, nil
}

func stopClient(_ clientInfo) {
	for _, pattern := range []string{"/opt/baidunetdisk/baidunetdisk", "baidunetdiskhost"} {
		exec.Command("pkill", "-f", pattern).Run()
	}
	time.Sleep(1500 * time.Millisecond)
}

func startClient(c clientInfo, user string) error {
	args := []string{"--no-sandbox"}
	if user != "" && user != "root" {
		cmdArgs := append([]string{"-u", user, "--", c.Exe}, args...)
		cmd := exec.Command("runuser", cmdArgs...)
		cmd.Env = os.Environ()
		cmd.Dir = c.Root
		if err := cmd.Start(); err == nil {
			return nil
		}
		cmd = exec.Command("sudo", append([]string{"-u", user, "--", c.Exe}, args...)...)
		cmd.Env = os.Environ()
		cmd.Dir = c.Root
		return cmd.Start()
	}
	cmd := exec.Command(c.Exe, args...)
	cmd.Dir = c.Root
	return cmd.Start()
}

func platformInstallCA(caPEM []byte, c clientInfo) error {
	if c.Resources != "" {
		_ = appendCACert(filepath.Join(c.Resources, "cacert.pem"), caPEM)
	}

	certPath := "/usr/local/share/ca-certificates/fuck_baidunetdisk.crt"
	if err := os.MkdirAll(filepath.Dir(certPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(certPath, caPEM, 0o644); err != nil {
		return err
	}
	if err := exec.Command("update-ca-certificates").Run(); err != nil {
		if err2 := exec.Command("update-ca-trust", "extract").Run(); err2 != nil {
			return fmt.Errorf("更新系统 CA 失败：%v；%v", err, err2)
		}
	}

	// Best effort for Chromium/Electron NSS DB (requires libnss3-tools).
	if u, lookupErr := user.Lookup(invokingUser()); lookupErr == nil {
		nssdb := filepath.Join(u.HomeDir, ".pki", "nssdb")
		if _, statErr := os.Stat(nssdb); statErr == nil {
			exec.Command("certutil", "-d", "sql:"+nssdb, "-A", "-t", "C,,", "-n", "fuck_baidunetdisk Local CA", "-i", certPath).Run()
		}
	}
	return nil
}

func flushDNS() {
	exec.Command("resolvectl", "flush-caches").Run()
	exec.Command("systemd-resolve", "--flush-caches").Run()
}
