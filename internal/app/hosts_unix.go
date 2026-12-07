//go:build darwin || linux

package app

import (
	"errors"
	"io"
	"os"
	"runtime"
	"strings"
	"syscall"

	"fuck_baidunetdisk/internal/filetxn"
)

// Docker bind-mounts its own /etc/hosts, so an atomic rename fails with EBUSY.
// Keep the usual atomic transaction on every non-container installation.
func replaceHosts(path string, data []byte, mode os.FileMode, uid, gid int) error {
	err := filetxn.AtomicReplace(path, data, mode, uid, gid)
	if err == nil || !errors.Is(err, syscall.EBUSY) || !dockerHostsMount(path) {
		return err
	}
	return writeMountedHosts(path, data)
}

func dockerHostsMount(path string) bool {
	if runtime.GOOS != "linux" || path != "/etc/hosts" || os.Getenv("FBN_DOCKER") != "1" {
		return false
	}
	if _, err := os.Stat("/.dockerenv"); err != nil {
		return false
	}
	info, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(info), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 5 && fields[4] == path {
			return true
		}
	}
	return false
}

// Only the container's regular, bind-mounted hosts file uses this non-atomic
// fallback. The caller has already recorded the backup and transaction intent.
func writeMountedHosts(path string, data []byte) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("mounted hosts is not a regular file")
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, opened) {
		return errors.New("mounted hosts changed before open")
	}
	original, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	write := func(content []byte) error {
		n, err := f.WriteAt(content, 0)
		if err != nil {
			return err
		}
		if n != len(content) {
			return io.ErrShortWrite
		}
		if err := f.Truncate(int64(len(content))); err != nil {
			return err
		}
		if err := f.Sync(); err != nil {
			return err
		}
		return filetxn.Verify(path, filetxn.Hash(content))
	}
	if err := write(data); err != nil {
		return errors.Join(err, write(original))
	}
	return nil
}
