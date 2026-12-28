package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"fuck_baidunetdisk/internal/opstate"
)

func TestProbeDirWritable(t *testing.T) {
	dir := t.TempDir()
	if err := probeDirWritable(dir); err != nil {
		t.Fatalf("probeDirWritable(%q) = %v, want nil", dir, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("probe left files behind: %v", entries)
	}
}

func TestProbeDirWritableMissingDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "missing")
	if err := probeDirWritable(dir); err == nil {
		t.Fatalf("probeDirWritable(%q) = nil, want error", dir)
	}
}

// TestProbeDirWritablePermissionDenied checks the real OS permission path.
// Windows uses an ACL deny entry; Unix uses a read-only directory. This is the
// closest local stand-in for the macOS App Management EPERM seen in issue #7.
func TestProbeDirWritablePermissionDenied(t *testing.T) {
	dir := t.TempDir()
	restore, err := denyDirWrite(dir)
	if err != nil {
		t.Skipf("cannot make directory read-only on %s: %v", runtime.GOOS, err)
	}
	defer restore()

	probeErr := probeDirWritable(dir)
	if probeErr == nil {
		t.Fatalf("probeDirWritable(%q) = nil, want permission error", dir)
	}
	if !errors.Is(probeErr, fs.ErrPermission) {
		t.Fatalf("probeDirWritable(%q) error = %v, want permission error", dir, probeErr)
	}
	if converted := clientResourcesWriteError(probeErr); !errors.Is(converted, ErrClientResourcesNotWritable) {
		t.Fatalf("clientResourcesWriteError(%v) = %v, want ErrClientResourcesNotWritable", probeErr, converted)
	}
}

func TestClientResourcesWriteErrorPermissionMessage(t *testing.T) {
	err := clientResourcesWriteError(fs.ErrPermission)
	if !errors.Is(err, ErrClientResourcesNotWritable) {
		t.Fatalf("clientResourcesWriteError(ErrPermission) = %v, want ErrClientResourcesNotWritable", err)
	}
	for _, want := range []string{
		"macOS 阻止了本工具修改百度网盘 App",
		"系统设置",
		"隐私与安全性",
		"App 管理",
		"Terminal/iTerm",
		"fuck_baidunetdisk",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not contain %q", err, want)
		}
	}
}

// TestAppendClientCACertsRollbackViaFileRecords covers the new install order:
// if trust installation fails after the client bundle was updated, the journal
// records must let a.fail remove exactly the appended block again.
func TestAppendClientCACertsRollbackViaFileRecords(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cacert.pem")
	original := []byte("original certificate bundle\n")
	if err := os.WriteFile(path, original, 0o644); err != nil {
		t.Fatal(err)
	}
	caPEM := []byte("-----BEGIN CERTIFICATE-----\nTEST-CA\n-----END CERTIFICATE-----")

	var records []opstate.FileRecord
	count, err := appendClientCACerts(dir, caPEM, "\n", func(rec opstate.FileRecord) error {
		records = append(records, rec)
		return nil
	})
	if err != nil || count != 1 {
		t.Fatalf("appendClientCACerts() = (%d, %v), want (1, nil)", count, err)
	}
	updated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), "TEST-CA") {
		t.Fatal("appended CA block not found in cacert.pem")
	}

	if err := restoreFileRecords(records); err != nil {
		t.Fatalf("restoreFileRecords() = %v, want nil", err)
	}
	restored, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(restored) != string(original) {
		t.Fatalf("restored content = %q, want %q", restored, original)
	}
	cleanupBackups(records)
}

type fakeTrustManager struct {
	removeCalls int
	removeErr   error
}

func (f *fakeTrustManager) Install(TrustContext) ([]opstate.TrustRecord, error) {
	return nil, nil
}

func (f *fakeTrustManager) Remove(*opstate.TrustRecord) error {
	f.removeCalls++
	return f.removeErr
}

// TestRollbackOperationForFailRemovesTrustWhenRestoreFails covers the fail
// path: even if restoring the client bundle fails, the system CA installed by
// this run must still be removed.
func TestRollbackOperationForFailRemovesTrustWhenRestoreFails(t *testing.T) {
	dir := t.TempDir()
	op := &opstate.Operation{
		Files: []opstate.FileRecord{{
			Path:     filepath.Join(dir, "cacert.pem"),
			Existed:  true,
			Backup:   filepath.Join(dir, "missing-backup.pem"),
			Modified: true,
		}},
		Trust: []opstate.TrustRecord{{Kind: "test-kind", Installed: true}},
	}
	tm := &fakeTrustManager{}
	err := rollbackOperationForFail(op, tm)
	if err == nil {
		t.Fatal("rollbackOperationForFail() = nil, want restore error")
	}
	if tm.removeCalls != 1 {
		t.Fatalf("removeTrustRecords calls = %d, want 1 even when restore fails", tm.removeCalls)
	}
	if !strings.Contains(err.Error(), "恢复配置失败") {
		t.Fatalf("error %q does not contain restore failure", err)
	}
}

// TestRollbackOperationForFailJoinsErrors checks both failures are reported.
func TestRollbackOperationForFailJoinsErrors(t *testing.T) {
	dir := t.TempDir()
	op := &opstate.Operation{
		Files: []opstate.FileRecord{{
			Path:     filepath.Join(dir, "cacert.pem"),
			Existed:  true,
			Backup:   filepath.Join(dir, "missing-backup.pem"),
			Modified: true,
		}},
		Trust: []opstate.TrustRecord{{Kind: "test-kind", Installed: true}},
	}
	tm := &fakeTrustManager{removeErr: errors.New("remove failed")}
	err := rollbackOperationForFail(op, tm)
	if err == nil {
		t.Fatal("rollbackOperationForFail() = nil, want joined error")
	}
	if tm.removeCalls != 1 {
		t.Fatalf("removeTrustRecords calls = %d, want 1", tm.removeCalls)
	}
	for _, want := range []string{"恢复配置失败", "移除系统证书失败"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not contain %q", err, want)
		}
	}
}

func TestClientResourcesWriteErrorOther(t *testing.T) {
	if err := clientResourcesWriteError(nil); err != nil {
		t.Fatalf("clientResourcesWriteError(nil) = %v, want nil", err)
	}
	err := clientResourcesWriteError(fs.ErrNotExist)
	if err == nil || errors.Is(err, ErrClientResourcesNotWritable) {
		t.Fatalf("clientResourcesWriteError(ErrNotExist) = %v, want a non-permission error", err)
	}
}

func denyDirWrite(dir string) (func(), error) {
	switch runtime.GOOS {
	case "windows":
		user := os.Getenv("USERNAME")
		if user == "" {
			return nil, errors.New("USERNAME is empty")
		}
		out, err := exec.Command("icacls", dir, "/deny", user+":(W)").CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("icacls deny: %v %s", err, strings.TrimSpace(string(out)))
		}
		return func() { _ = exec.Command("icacls", dir, "/remove:d", user).Run() }, nil
	default:
		if os.Geteuid() == 0 {
			return nil, errors.New("running as root ignores directory modes")
		}
		info, err := os.Stat(dir)
		if err != nil {
			return nil, err
		}
		old := info.Mode().Perm()
		if err := os.Chmod(dir, 0o555); err != nil {
			return nil, err
		}
		return func() { _ = os.Chmod(dir, old) }, nil
	}
}
