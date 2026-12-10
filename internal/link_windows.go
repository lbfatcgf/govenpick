//go:build windows

package internal

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// fileAttributeReparsePoint 是 Windows 的 FILE_ATTRIBUTE_REPARSE_POINT，目录联接也带有该属性。
const fileAttributeReparsePoint = 0x400

// isLink 判断路径是否为软链接或目录联接。
func isLink(path string, info os.FileInfo) bool {
	if info.Mode()&os.ModeSymlink != 0 {
		return true
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attrs, err := syscall.GetFileAttributes(p)
	if err != nil {
		return false
	}
	return attrs&fileAttributeReparsePoint != 0
}

// removeLink 删除软链接或目录联接（目标不会被删除）。
func removeLink(path string) error {
	if err := os.Remove(path); err == nil {
		return nil
	}
	out, err := exec.Command("cmd", "/c", "rmdir", path).CombinedOutput()
	if err == nil {
		return nil
	}
	return fmt.Errorf("%v (%s)", err, string(out))
}
