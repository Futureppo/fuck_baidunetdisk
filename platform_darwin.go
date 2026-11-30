//go:build darwin

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func findClient() (clientInfo, error) {
	patterns := []string{"/Applications/*.app"}
	if home := os.Getenv("HOME"); home != "" {
		patterns = append(patterns, filepath.Join(home, "Applications", "*.app"))
	}
	for _, pattern := range patterns {
		candidates, _ := filepath.Glob(pattern)
		for _, app := range candidates {
			name := filepath.Base(app)
			lower := strings.ToLower(name)
			if !strings.Contains(lower, "baidunetdisk") && !strings.Contains(name, "百度网盘") {
				continue
			}
			resources := filepath.Join(app, "Contents", "Resources")
			if _, err := os.Stat(resources); err == nil {
				return clientInfo{Root: app, AppPath: app, Resources: resources, Name: name}, nil
			}
		}
	}
	return clientInfo{}, errors.New("未找到百度网盘.app（/Applications）")
}

func stopClient(c clientInfo) {
	for _, pattern := range []string{"BaiduNetdisk", "百度网盘"} {
		exec.Command("pkill", "-f", pattern).Run()
	}
	time.Sleep(1500 * time.Millisecond)
}

func startClient(c clientInfo, user string) error {
	if user != "" && user != "root" {
		return exec.Command("sudo", "-u", user, "open", "-a", c.AppPath).Start()
	}
	return exec.Command("open", "-a", c.AppPath).Start()
}

func platformInstallCA(caPEM []byte, c clientInfo) error {
	if c.Resources != "" {
		_ = appendCACert(filepath.Join(c.Resources, "cacert.pem"), caPEM)
	}

	if err := os.MkdirAll(appDir(), 0o755); err != nil {
		return err
	}
	certPath := filepath.Join(appDir(), "ca-cert.pem")
	if err := os.WriteFile(certPath, caPEM, 0o644); err != nil {
		return err
	}
	out, err := exec.Command(
		"security", "add-trusted-cert", "-d", "-r", "trustRoot",
		"-k", "/Library/Keychains/System.keychain", certPath,
	).CombinedOutput()
	if err != nil {
		return fmt.Errorf("security 安装 CA 失败：%v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func flushDNS() {
	exec.Command("dscacheutil", "-flushcache").Run()
	exec.Command("killall", "-HUP", "mDNSResponder").Run()
}
