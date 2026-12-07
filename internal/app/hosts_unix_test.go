//go:build darwin || linux

package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteMountedHosts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts")
	if err := os.WriteFile(path, []byte("original long hosts content\n"), 0640); err != nil {
		t.Fatal(err)
	}
	for _, content := range []string{"short\n", "a longer replacement for hosts\n", ""} {
		if err := writeMountedHosts(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil || string(got) != content {
			t.Fatalf("got %q, err %v; want %q", got, err, content)
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0640 {
			t.Fatalf("mode not preserved: %v, %v", info, err)
		}
	}
	link := filepath.Join(filepath.Dir(path), "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := writeMountedHosts(link, []byte("bad")); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestDockerHostsMountRequiresExactPathAndOptIn(t *testing.T) {
	t.Setenv("FBN_DOCKER", "")
	if dockerHostsMount("/etc/hosts") {
		t.Fatal("Docker mode must be explicitly enabled")
	}
	t.Setenv("FBN_DOCKER", "1")
	if dockerHostsMount(filepath.Join(t.TempDir(), "hosts")) {
		t.Fatal("fallback must be restricted to /etc/hosts")
	}
}
