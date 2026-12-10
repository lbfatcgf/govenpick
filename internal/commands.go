package internal

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/lbfatcgf/govenpick/internal/versiontag"
)

const (
	releaseDirName = "release"
	cacheDirName   = "cache"
	defaultDirName = "default"
)

// downloadClient 用于下载安装包，大文件下载耗时较长，因此放宽超时时间。
var downloadClient = &http.Client{Timeout: 30 * time.Minute}

// releasePath 返回 $install_dir/release 下拼接 elem 后的路径。
func releasePath(elem ...string) string {
	return filepath.Join(append([]string{install_dir, releaseDirName}, elem...)...)
}

// cachePath 返回 $install_dir/cache 下拼接 elem 后的路径。
func cachePath(elem ...string) string {
	return filepath.Join(append([]string{install_dir, cacheDirName}, elem...)...)
}

// defaultPath 返回 $install_dir/default。
func defaultPath() string {
	return filepath.Join(install_dir, defaultDirName)
}

// versionPath 返回 $install_dir/release/$version。
func versionPath(version string) string {
	return releasePath(version)
}

// normalizeAndCheck 规范化版本号并校验格式，避免版本号中出现路径分隔符。
func normalizeAndCheck(version string) (string, error) {
	v := versiontag.NormalizeVersion(version)
	if v == "" {
		return "", errors.New("版本号不能为空")
	}
	if !versiontag.IsValidVersion(v) {
		return "", fmt.Errorf("非法的版本号: %s", version)
	}
	return v, nil
}

// lsFunc 打印 $install_dir/release 下的第一层目录列表，每个目录即一个已安装版本。
func lsFunc(w io.Writer) error {
	versions, err := listLocal()
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		fmt.Fprintln(w, "没有已安装的版本")
		return nil
	}
	for _, version := range versions {
		fmt.Fprintln(w, version)
	}
	return nil
}

// listLocal 返回 $install_dir/release 下的第一层目录名，即已安装的版本列表，按版本号升序排列。
func listLocal() ([]string, error) {
	entries, err := os.ReadDir(releasePath())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("读取版本目录失败: %w", err)
	}
	versions := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		versions = append(versions, entry.Name())
	}
	sort.Slice(versions, func(i, j int) bool {
		return versiontag.CompareVersion(versions[i], versions[j]) < 0
	})
	return versions, nil
}

// isInstalled 判断指定版本是否已经安装在 release 目录下。
func isInstalled(version string) bool {
	info, err := os.Stat(versionPath(version))
	return err == nil && info.IsDir()
}

// installFunc 安装指定版本；已安装时跳过下载。安装后如果本地只有一个版本，自动创建 default 软链接。
func installFunc(version string, w io.Writer) error {
	v, err := normalizeAndCheck(version)
	if err != nil {
		return err
	}
	if isInstalled(v) {
		fmt.Fprintf(w, "%s 已安装，跳过下载\n", v)
		return linkDefaultIfOnlyOne(w)
	}

	fmt.Fprintln(w, "正在获取可下载版本列表...")
	list, err := listRemote()
	if err != nil {
		return err
	}
	elem, ok := versiontag.FindVersion(list, v)
	if !ok {
		return fmt.Errorf("未找到版本 %s", v)
	}
	info, ok := elem.FindFile(runtime.GOOS, runtime.GOARCH)
	if !ok {
		return fmt.Errorf("版本 %s 没有适用于 %s/%s 的安装包", v, runtime.GOOS, runtime.GOARCH)
	}

	if err := downloadFile(info, w); err != nil {
		return err
	}
	if err := installArchive(info, v, w); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s 安装完成: %s\n", v, versionPath(v))
	return linkDefaultIfOnlyOne(w)
}

// installArchive 把缓存中的安装包解压到 $install_dir/release/$version。
func installArchive(info versiontag.VersionInfo, version string, w io.Writer) error {
	archive := cachePath(filepath.Base(info.Filename))
	if _, err := os.Stat(archive); err != nil {
		return fmt.Errorf("安装包不存在: %w", err)
	}

	release := releasePath()
	if err := os.MkdirAll(release, 0o755); err != nil {
		return fmt.Errorf("创建安装目录失败: %w", err)
	}
	staging, err := os.MkdirTemp(release, ".installing-"+version+"-")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(staging)

	fmt.Fprintf(w, "正在解压 %s\n", filepath.Base(archive))
	if err := extractArchive(archive, staging); err != nil {
		return fmt.Errorf("解压 %s 失败: %w", filepath.Base(archive), err)
	}
	entries, err := os.ReadDir(staging)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("安装包 %s 为空", filepath.Base(archive))
	}

	target := versionPath(version)
	if err := os.RemoveAll(target); err != nil {
		return fmt.Errorf("清理旧版本目录失败: %w", err)
	}
	if err := os.Rename(staging, target); err != nil {
		return fmt.Errorf("安装 %s 失败: %w", version, err)
	}
	return nil
}

// linkDefaultIfOnlyOne 在本地只有一个版本时把它设置为默认版本。
func linkDefaultIfOnlyOne(w io.Writer) error {
	versions, err := listLocal()
	if err != nil {
		return err
	}
	if len(versions) != 1 {
		return nil
	}
	return setDefault(versions[0], w)
}

// uninstallFunc 删除 $install_dir/release/$version，不处理 default 软链接。
func uninstallFunc(version string, w io.Writer) error {
	v, err := normalizeAndCheck(version)
	if err != nil {
		return err
	}
	if !isInstalled(v) {
		return fmt.Errorf("%s 未安装", v)
	}
	if err := os.RemoveAll(versionPath(v)); err != nil {
		return fmt.Errorf("卸载 %s 失败: %w", v, err)
	}
	fmt.Fprintf(w, "已卸载 %s\n", v)
	return nil
}

// useFunc 切换默认版本；目标版本不存在时先尝试安装。
func useFunc(version string, w io.Writer) error {
	v, err := normalizeAndCheck(version)
	if err != nil {
		return err
	}
	if !isInstalled(v) {
		fmt.Fprintf(w, "%s 未安装，开始安装\n", v)
		if err := installFunc(v, w); err != nil {
			return err
		}
	}
	return setDefault(v, w)
}

// setDefault 把 $install_dir/default 软链接指向 $install_dir/release/$version。
func setDefault(version string, w io.Writer) error {
	target := versionPath(version)
	if !isInstalled(version) {
		return fmt.Errorf("版本 %s 未安装", version)
	}
	link := defaultPath()
	if current, err := os.Readlink(link); err == nil && filepath.Clean(current) == filepath.Clean(target) {
		fmt.Fprintf(w, "当前版本: %s\n", version)
		return nil
	}
	if err := replaceSymlink(link, target); err != nil {
		return err
	}
	fmt.Fprintf(w, "已切换默认版本: %s\n", version)
	return nil
}

// replaceSymlink 用软链接 link 指向 target，已存在的旧链接会被替换。
func replaceSymlink(link, target string) error {
	if info, err := os.Lstat(link); err == nil {
		if !isLink(link, info) {
			return fmt.Errorf("%s 已存在且不是软链接，拒绝覆盖", link)
		}
		if err := removeLink(link); err != nil {
			return fmt.Errorf("删除旧链接 %s 失败: %w", link, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("检查 %s 失败: %w", link, err)
	}

	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		return fmt.Errorf("创建目录 %s 失败: %w", filepath.Dir(link), err)
	}

	symlinkErr := os.Symlink(target, link)
	if symlinkErr == nil {
		return nil
	}
	if runtime.GOOS == "windows" {
		// Windows 普通用户通常没有创建符号链接的权限，退回到不需要管理员权限的目录联接。
		out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput()
		if err == nil {
			return nil
		}
		return fmt.Errorf("创建软链接 %s 失败: %v (%s)", link, symlinkErr, strings.TrimSpace(string(out)))
	}
	return fmt.Errorf("创建软链接 %s 失败: %w", link, symlinkErr)
}

// clearCacheFunc 清空 $install_dir/cache 目录。
func clearCacheFunc(w io.Writer) error {
	dir := cachePath()
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("清空缓存失败: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建缓存目录失败: %w", err)
	}
	fmt.Fprintln(w, "缓存已清空")
	return nil
}

// downloadFile 从 source_list 中依次尝试下载安装包到 $install_dir/cache。
func downloadFile(info versiontag.VersionInfo, w io.Writer) error {
	filename := strings.TrimSpace(info.Filename)
	if filename == "" {
		return errors.New("下载文件名称为空")
	}
	dest := cachePath(filepath.Base(filename))
	if err := os.MkdirAll(cachePath(), 0o755); err != nil {
		return fmt.Errorf("创建缓存目录失败: %w", err)
	}

	// 已缓存且校验通过时直接复用。
	if info.Sha256 != "" {
		if sum, err := hashFile(dest); err == nil && strings.EqualFold(sum, info.Sha256) {
			fmt.Fprintf(w, "已存在缓存文件: %s\n", dest)
			return nil
		}
	} else if st, err := os.Stat(dest); err == nil && st.Size() > 0 {
		fmt.Fprintf(w, "已存在缓存文件: %s\n", dest)
		return nil
	}

	if len(source_list) == 0 {
		return errors.New("没有可用的下载源")
	}
	var errs []error
	for _, source := range source_list {
		url := info.DownloadUrl(source)
		if url == "" {
			continue
		}
		fmt.Fprintf(w, "正在下载: %s\n", url)
		if err := downloadTo(url, dest, info.Sha256); err != nil {
			fmt.Fprintf(w, "下载失败，尝试下一个源: %v\n", err)
			errs = append(errs, fmt.Errorf("%s: %w", url, err))
			continue
		}
		fmt.Fprintf(w, "下载完成: %s\n", dest)
		return nil
	}
	if len(errs) == 0 {
		return fmt.Errorf("下载 %s 失败: 没有可用的下载链接", filename)
	}
	return fmt.Errorf("下载 %s 失败: %w", filename, errors.Join(errs...))
}

// downloadTo 下载 url 到 dest，可选校验 sha256，先写临时文件再重命名。
func downloadTo(url, dest, sha string) error {
	resp, err := downloadClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	tmp, err := os.CreateTemp(filepath.Dir(dest), ".download-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		tmp.Close()
		os.Remove(tmpName)
	}()

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if sha != "" {
		sum, err := hashFile(tmpName)
		if err != nil {
			return err
		}
		if !strings.EqualFold(sum, sha) {
			return fmt.Errorf("sha256 校验失败: 期望 %s, 实际 %s", sha, sum)
		}
	}

	if err := os.Rename(tmpName, dest); err != nil {
		// Windows 下目标文件已存在时 rename 会失败，先删除再重试。
		if _, statErr := os.Stat(dest); statErr == nil {
			if rmErr := os.Remove(dest); rmErr != nil {
				return err
			}
			return os.Rename(tmpName, dest)
		}
		return err
	}
	return nil
}

// hashFile 计算文件的 sha256。
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
