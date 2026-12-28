package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"fuck_baidunetdisk/internal/opstate"
)

// ErrClientResourcesNotWritable reports that the operating system blocked
// creating a file inside the client's resources directory. On macOS 15 this
// is usually App Management (TCC) protecting another app's bundle, even from
// root.
var ErrClientResourcesNotWritable = errors.New("百度网盘 App 目录不可写")

const macAppManagementHint = "macOS 阻止了本工具修改百度网盘 App。请打开“系统设置 → 隐私与安全性 → App 管理”，允许 Terminal/iTerm（你运行本工具的终端）和 fuck_baidunetdisk，然后重试。"

// probeDirWritable verifies that dir accepts creating and deleting a temporary
// file. It intentionally uses the same class of operation (create a file in
// the directory) that installing the client certificate bundle needs.
func probeDirWritable(dir string) error {
	if dir == "" {
		return nil
	}
	f, err := os.CreateTemp(dir, ".fuck_baidunetdisk-write-check-*")
	if err != nil {
		return err
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		os.Remove(name)
		return err
	}
	return os.Remove(name)
}

// clientResourcesWriteError converts a probe failure into the user-facing
// error. Permission failures get the dedicated macOS App Management message.
func clientResourcesWriteError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, fs.ErrPermission) {
		return fmt.Errorf("%w：%s（%v）", ErrClientResourcesNotWritable, macAppManagementHint, err)
	}
	return fmt.Errorf("检查百度网盘 App 目录可写性失败：%w", err)
}

// rollbackOperationForFail restores runtime configuration and removes any
// system trust installed by this run. Both steps are always attempted so a
// configuration restore failure cannot leave the system CA installed.
func rollbackOperationForFail(op *opstate.Operation, tm TrustManager) error {
	if op == nil {
		return nil
	}
	var errs []error
	if err := RestoreOperationConfig(op); err != nil {
		errs = append(errs, fmt.Errorf("恢复配置失败：%w", err))
	}
	if err := removeTrustRecords(tm, op.Trust); err != nil {
		errs = append(errs, fmt.Errorf("移除系统证书失败：%w", err))
	}
	return errors.Join(errs...)
}
