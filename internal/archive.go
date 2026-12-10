package internal

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// extractArchive 根据扩展名把安装包解压到 destDir。
// Go 官方安装包都带一层 go/ 顶层目录，解压时会被去掉。
func extractArchive(archivePath, destDir string) error {
	lower := strings.ToLower(archivePath)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return extractZip(archivePath, destDir)
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return extractTarGz(archivePath, destDir)
	default:
		return fmt.Errorf("不支持的安装包格式: %s", filepath.Base(archivePath))
	}
}

// extractTarGz 解压 tar.gz 安装包。
func extractTarGz(archivePath, destDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}

		rel, ok, err := archiveEntryPath(hdr.Name)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		target, err := secureJoin(destDir, rel)
		if err != nil {
			return err
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, entryMode(hdr.Mode, true)); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := writeArchiveFile(target, tr, hdr.Mode); err != nil {
				return err
			}
		case tar.TypeSymlink:
			link := linkName(hdr.Linkname)
			if err := checkLinkTarget(target, link, destDir); err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(link, target); err != nil {
				return fmt.Errorf("创建软链接 %s 失败: %w", target, err)
			}
		case tar.TypeLink:
			linkRel, ok, err := archiveEntryPath(hdr.Linkname)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			linkTarget, err := secureJoin(destDir, linkRel)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Link(linkTarget, target); err != nil {
				return err
			}
		default:
			// 忽略设备文件等特殊类型。
		}
	}
}

// extractZip 解压 zip 安装包。
func extractZip(archivePath, destDir string) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer zr.Close()

	for _, zf := range zr.File {
		rel, ok, err := archiveEntryPath(zf.Name)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		target, err := secureJoin(destDir, rel)
		if err != nil {
			return err
		}

		if zf.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}

		mode := zf.Mode()
		if mode&os.ModeSymlink != 0 {
			if err := extractZipSymlink(zf, target, destDir); err != nil {
				return err
			}
			continue
		}

		rc, err := zf.Open()
		if err != nil {
			return err
		}
		writeErr := writeArchiveFile(target, rc, int64(mode.Perm()))
		closeErr := rc.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

// extractZipSymlink 还原 zip 中的软链接。
func extractZipSymlink(zf *zip.File, target, destDir string) error {
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	data, err := io.ReadAll(io.LimitReader(rc, 4096))
	closeErr := rc.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	link := linkName(string(data))
	if err := checkLinkTarget(target, link, destDir); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.Symlink(link, target)
}

// archiveEntryPath 把压缩包内的路径转换为相对 destDir 的路径。
// ok 为 false 表示该条目可以跳过（例如 go/ 顶层目录本身）。
func archiveEntryPath(name string) (string, bool, error) {
	name = filepath.ToSlash(strings.TrimSpace(name))
	name = strings.TrimPrefix(name, "./")
	name = strings.TrimLeft(name, "/")
	if name == "" || name == "." {
		return "", false, nil
	}

	parts := strings.Split(name, "/")
	if strings.EqualFold(parts[0], "go") {
		parts = parts[1:]
	}
	if len(parts) == 0 {
		return "", false, nil
	}
	for _, part := range parts {
		if part == ".." {
			return "", false, fmt.Errorf("安装包包含非法路径: %s", name)
		}
	}

	rel := filepath.Join(parts...)
	if rel == "" || rel == "." {
		return "", false, nil
	}
	if !filepath.IsLocal(rel) {
		return "", false, fmt.Errorf("安装包包含非法路径: %s", name)
	}
	return rel, true, nil
}

// secureJoin 把 rel 安全地拼接到 destDir 下，拒绝越界路径。
func secureJoin(destDir, rel string) (string, error) {
	target := filepath.Join(destDir, rel)
	check, err := filepath.Rel(destDir, target)
	if err != nil {
		return "", err
	}
	if check == ".." || strings.HasPrefix(check, ".."+string(filepath.Separator)) || filepath.IsAbs(check) {
		return "", fmt.Errorf("安装包包含非法路径: %s", rel)
	}
	return target, nil
}

// checkLinkTarget 拒绝指向解压目录之外的软链接。
func checkLinkTarget(linkPath, linkTarget, destDir string) error {
	if linkTarget == "" {
		return fmt.Errorf("安装包包含空的软链接: %s", linkPath)
	}
	if filepath.IsAbs(linkTarget) {
		return fmt.Errorf("安装包包含绝对路径软链接: %s", linkTarget)
	}
	resolved := filepath.Join(filepath.Dir(linkPath), linkTarget)
	rel, err := filepath.Rel(destDir, resolved)
	if err != nil {
		return err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("安装包包含越界软链接: %s", linkTarget)
	}
	return nil
}

// linkName 去掉软链接目标中的 go/ 顶层前缀。
func linkName(link string) string {
	link = filepath.ToSlash(strings.TrimSpace(link))
	if strings.HasPrefix(link, "go/") {
		return strings.TrimPrefix(link, "go/")
	}
	return link
}

// writeArchiveFile 把 r 的内容写入 target，并设置文件权限。
func writeArchiveFile(target string, r io.Reader, mode int64) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, entryMode(mode, false))
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, r)
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

// entryMode 把压缩包中的权限转换为可用的文件权限。
func entryMode(mode int64, dir bool) os.FileMode {
	m := os.FileMode(mode).Perm()
	if m == 0 {
		if dir {
			return 0o755
		}
		return 0o644
	}
	if dir {
		m |= 0o111
	}
	return m
}
