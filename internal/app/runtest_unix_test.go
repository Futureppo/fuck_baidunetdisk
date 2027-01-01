//go:build darwin || linux

package app

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"fuck_baidunetdisk/internal/opstate"
)

// fakeTrust records Install/Remove calls.
type fakeTrust struct {
	installCalls int
	removeCalls  int
	installErr   error
	removeErr    error
	installOrder *[]string
}

func (f *fakeTrust) Install(ctx TrustContext) ([]opstate.TrustRecord, error) {
	f.installCalls++
	if f.installOrder != nil {
		*f.installOrder = append(*f.installOrder, "trust")
	}
	if f.installErr != nil {
		return nil, f.installErr
	}
	return []opstate.TrustRecord{{Kind: opstate.TrustDarwinSystem, Installed: true}}, nil
}

func (f *fakeTrust) Remove(rec *opstate.TrustRecord) error {
	f.removeCalls++
	return f.removeErr
}

func TestProbeClientResourcesWritablePermissionDenied(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	err := probeClientResourcesWritable(dir)
	if runtime.GOOS != "darwin" {
		if err != nil {
			t.Fatalf("probe should be a no-op outside darwin: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatal("expected permission error for read-only Resources dir")
	}
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("error should wrap fs.ErrPermission: %v", err)
	}
	if !strings.Contains(err.Error(), "App 管理") {
		t.Fatalf("error should mention App Management settings: %v", err)
	}
}

func TestProbeClientResourcesWritableOK(t *testing.T) {
	dir := t.TempDir()
	if err := probeClientResourcesWritable(dir); err != nil {
		t.Fatalf("writable dir should pass probe: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("probe left files behind: %v", entries)
	}
}

// TestInstallTrustAndBundleOrder verifies that the client bundle is modified
// before the system CA is installed: a failed bundle write must not leave a
// system CA behind (issue #7).
func TestInstallTrustAndBundleOrder(t *testing.T) {
	dir := t.TempDir()
	resources := filepath.Join(dir, "Resources")
	if err := os.MkdirAll(resources, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(resources, "cacert.pem"), []byte("orig\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Make the backup path a directory so WriteBackup fails.
	if err := os.MkdirAll(filepath.Join(resources, "cacert.pem.speedup-backup"), 0o755); err != nil {
		t.Fatal(err)
	}

	trust := &fakeTrust{}
	store, err := opstate.Begin(filepath.Join(dir, "journal.json"), &opstate.Operation{Platform: "test"})
	if err != nil {
		t.Fatal(err)
	}
	a := &app{
		client: clientInfo{Resources: resources, Root: dir, Exe: filepath.Join(dir, "app")},
		user:   "tester",
		trust:  trust,
		store:  store,
		caPEM:  []byte("CA"),
	}

	if err := a.installTrustAndBundle(); err == nil {
		t.Fatal("expected installTrustAndBundle to fail")
	}
	if trust.installCalls != 0 {
		t.Fatalf("trust.Install must not run before the bundle write succeeds, calls=%d", trust.installCalls)
	}
}

func TestInstallTrustAndBundleSuccessOrder(t *testing.T) {
	dir := t.TempDir()
	resources := filepath.Join(dir, "Resources")
	if err := os.MkdirAll(resources, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(resources, "cacert.pem"), []byte("orig\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	order := []string{}
	trust := &fakeTrust{installOrder: &order}
	store, err := opstate.Begin(filepath.Join(dir, "journal.json"), &opstate.Operation{Platform: "test"})
	if err != nil {
		t.Fatal(err)
	}
	a := &app{
		client: clientInfo{Resources: resources, Root: dir, Exe: filepath.Join(dir, "app")},
		user:   "tester",
		trust:  trust,
		store:  store,
		caPEM:  []byte("CA"),
	}

	if err := a.installTrustAndBundle(); err != nil {
		t.Fatalf("installTrustAndBundle failed: %v", err)
	}
	if trust.installCalls != 1 {
		t.Fatalf("trust.Install should be called once, calls=%d", trust.installCalls)
	}
	data, err := os.ReadFile(filepath.Join(resources, "cacert.pem"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "CA") {
		t.Fatalf("cacert.pem was not updated: %q", data)
	}
}

func TestFailRollsBackTrustEvenWhenConfigRestoreFails(t *testing.T) {
	dir := t.TempDir()
	// Journal with a file record whose restore will fail (backup missing).
	op := &opstate.Operation{
		Platform: "test",
		Files: []opstate.FileRecord{{
			Path:     filepath.Join(dir, "missing-target"),
			Backup:   filepath.Join(dir, "missing-backup"),
			Modified: true,
		}},
		Trust: []opstate.TrustRecord{{
			Kind:      opstate.TrustDarwinSystem,
			Installed: true,
		}},
	}
	store, err := opstate.Begin(filepath.Join(dir, "journal.json"), op)
	if err != nil {
		t.Fatal(err)
	}
	trust := &fakeTrust{}
	a := &app{store: store, trust: trust}

	if err := a.fail(errors.New("boom")); err == nil {
		t.Fatal("fail should return an error")
	}
	if trust.removeCalls != 1 {
		t.Fatalf("removeTrustRecords should run even when config restore fails, calls=%d", trust.removeCalls)
	}
}
