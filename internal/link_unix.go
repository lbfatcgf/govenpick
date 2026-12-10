//go:build !windows

package internal

import "os"

// isLink 判断路径是否为软链接。
func isLink(_ string, info os.FileInfo) bool {
	return info.Mode()&os.ModeSymlink != 0
}

// removeLink 删除软链接（目标不会被删除）。
func removeLink(path string) error {
	return os.Remove(path)
}
