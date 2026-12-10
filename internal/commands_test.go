package internal

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/lbfatcgf/govenpick/internal/versiontag"
)

func TestListLocal(t *testing.T) {
	setupInstallDir(t)
	for _, version := range []string{"go1.21.0", "go1.9.7", "go1.16.3"} {
		if err := os.MkdirAll(releasePath(version), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(releasePath(".hidden"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(releasePath("not-a-dir"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := listLocal()
	if err != nil {
		t.Fatalf("listLocal() 出错: %v", err)
	}
	want := []string{"go1.9.7", "go1.16.3", "go1.21.0"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("listLocal() = %v, 期望 %v", got, want)
	}
}

func TestListLocalNoReleaseDir(t *testing.T) {
	setupInstallDir(t)
	got, err := listLocal()
	if err != nil {
		t.Fatalf("listLocal() 出错: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("listLocal() = %v, 期望空列表", got)
	}
}

func TestLsFunc(t *testing.T) {
	setupInstallDir(t)
	var buf bytes.Buffer
	if err := lsFunc(&buf); err != nil {
		t.Fatalf("lsFunc() 出错: %v", err)
	}
	if !strings.Contains(buf.String(), "没有已安装的版本") {
		t.Fatalf("空目录输出 = %q", buf.String())
	}

	for _, version := range []string{"go1.16.3", "go1.21.0"} {
		if err := os.MkdirAll(releasePath(version), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := setDefault("go1.16.3", io.Discard); err != nil {
		t.Fatalf("setDefault() 出错: %v", err)
	}

	buf.Reset()
	if err := lsFunc(&buf); err != nil {
		t.Fatalf("lsFunc() 出错: %v", err)
	}
	if got := buf.String(); got != "go1.16.3\ngo1.21.0\n" {
		t.Fatalf("lsFunc 输出 = %q", got)
	}
}

func TestIsInstalled(t *testing.T) {
	setupInstallDir(t)
	if isInstalled("go1.16.3") {
		t.Fatal("未安装的版本不应返回 true")
	}
	if err := os.MkdirAll(releasePath("go1.16.3"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !isInstalled("go1.16.3") {
		t.Fatal("已安装的版本应返回 true")
	}
}

func TestInstallFuncEndToEnd(t *testing.T) {
	setupInstallDir(t)
	version := "go1.16.3"
	filename, archive := testArchiveFor(t, version)
	srv := newVersionServer(t, version, archive)
	listRemoteURL = srv.URL + "/versions.json"
	source_list = []string{srv.URL}

	var out bytes.Buffer
	if err := installFunc("1.16.3", &out); err != nil {
		t.Fatalf("installFunc() 出错: %v\n输出: %s", err, out.String())
	}

	installed := versionPath(version)
	if !isInstalled(version) {
		t.Fatalf("版本 %s 应已安装", version)
	}
	if got := readFile(t, filepath.Join(installed, "bin", "go")); got != "fake-go-binary" {
		t.Fatalf("bin/go 内容 = %q", got)
	}
	if got := readFile(t, filepath.Join(installed, "VERSION")); got != version {
		t.Fatalf("VERSION 内容 = %q", got)
	}
	assertLinkTarget(t, defaultPath(), installed)

	if got := readFile(t, cachePath(filename)); string(got) != string(archive) {
		t.Fatal("安装包应保留在缓存目录")
	}
	if runtime.GOOS != "windows" {
		st, err := os.Stat(filepath.Join(installed, "bin", "go"))
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm()&0o111 == 0 {
			t.Fatalf("bin/go 应具有可执行权限，实际为 %v", st.Mode())
		}
	}
	if !strings.Contains(out.String(), "安装完成") {
		t.Fatalf("输出应包含安装完成，实际为 %q", out.String())
	}
}

func TestInstallFuncAlreadyInstalled(t *testing.T) {
	setupInstallDir(t)
	version := "go1.16.3"
	if err := os.MkdirAll(versionPath(version), 0o755); err != nil {
		t.Fatal(err)
	}

	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		http.Error(w, "不应请求版本列表", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	if err := installFunc("go1.16.3", io.Discard); err != nil {
		t.Fatalf("已安装版本不应报错: %v", err)
	}
	if got := atomic.LoadInt32(&requests); got != 0 {
		t.Fatalf("已安装版本不应请求远程列表，实际请求 %d 次", got)
	}
	assertLinkTarget(t, defaultPath(), versionPath(version))
}

func TestInstallFuncSecondVersionKeepsDefault(t *testing.T) {
	setupInstallDir(t)
	if err := os.MkdirAll(versionPath("go1.15.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := setDefault("go1.15.0", io.Discard); err != nil {
		t.Fatal(err)
	}

	version := "go1.16.3"
	_, archive := testArchiveFor(t, version)
	srv := newVersionServer(t, version, archive)
	listRemoteURL = srv.URL + "/versions.json"
	source_list = []string{srv.URL}

	if err := installFunc(version, io.Discard); err != nil {
		t.Fatalf("installFunc() 出错: %v", err)
	}
	assertLinkTarget(t, defaultPath(), versionPath("go1.15.0"))
}

func TestInstallFuncUnknownVersion(t *testing.T) {
	setupInstallDir(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"version":"go1.15.0","stable":true,"files":[]}]`))
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	err := installFunc("go1.16.3", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "未找到版本") {
		t.Fatalf("installFunc() = %v, 期望未找到版本", err)
	}
}

func TestInstallFuncUnsupportedPlatform(t *testing.T) {
	setupInstallDir(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"version":"go1.16.3","stable":true,"files":[{"filename":"go1.16.3.plan9-mips.tar.gz","os":"plan9","arch":"mips","version":"go1.16.3","kind":"archive"}]}]`))
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	err := installFunc("go1.16.3", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "没有适用于") {
		t.Fatalf("installFunc() = %v, 期望没有适用于当前平台的安装包", err)
	}
}

func TestInstallFuncInvalidVersion(t *testing.T) {
	setupInstallDir(t)
	for _, version := range []string{"../../evil", "1.16.3/../../evil", "", "golang"} {
		if err := installFunc(version, io.Discard); err == nil {
			t.Fatalf("installFunc(%q) 应返回错误", version)
		}
	}
}

func TestUseFuncSwitchesVersion(t *testing.T) {
	setupInstallDir(t)
	for _, version := range []string{"go1.16.3", "go1.21.0"} {
		if err := os.MkdirAll(versionPath(version), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := setDefault("go1.16.3", io.Discard); err != nil {
		t.Fatal(err)
	}

	if err := useFunc("go1.21.0", io.Discard); err != nil {
		t.Fatalf("useFunc() 出错: %v", err)
	}
	assertLinkTarget(t, defaultPath(), versionPath("go1.21.0"))
}

func TestUseFuncInstallsMissingVersion(t *testing.T) {
	setupInstallDir(t)
	version := "go1.16.3"
	_, archive := testArchiveFor(t, version)
	srv := newVersionServer(t, version, archive)
	listRemoteURL = srv.URL + "/versions.json"
	source_list = []string{srv.URL}

	if err := useFunc("1.16.3", io.Discard); err != nil {
		t.Fatalf("useFunc() 出错: %v", err)
	}
	if !isInstalled(version) {
		t.Fatalf("useFunc 应自动安装 %s", version)
	}
	assertLinkTarget(t, defaultPath(), versionPath(version))
}

func TestUninstallFunc(t *testing.T) {
	setupInstallDir(t)
	version := "go1.16.3"
	if err := os.MkdirAll(versionPath(version), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := setDefault(version, io.Discard); err != nil {
		t.Fatal(err)
	}

	if err := uninstallFunc("1.16.3", io.Discard); err != nil {
		t.Fatalf("uninstallFunc() 出错: %v", err)
	}
	if isInstalled(version) {
		t.Fatal("版本目录应被删除")
	}
	if _, err := os.Lstat(defaultPath()); err != nil {
		t.Fatalf("卸载不应处理 default 软链接，Lstat 返回 %v", err)
	}
}

func TestUninstallFuncNotInstalled(t *testing.T) {
	setupInstallDir(t)
	if err := uninstallFunc("go1.16.3", io.Discard); err == nil {
		t.Fatal("卸载未安装版本应返回错误")
	}
	if err := uninstallFunc("../../evil", io.Discard); err == nil {
		t.Fatal("非法版本号应返回错误")
	}
}

func TestSetDefaultMissingVersion(t *testing.T) {
	setupInstallDir(t)
	if err := setDefault("go1.16.3", io.Discard); err == nil {
		t.Fatal("切换未安装版本应返回错误")
	}
}

func TestReplaceSymlinkRejectsRealDir(t *testing.T) {
	setupInstallDir(t)
	if err := os.MkdirAll(defaultPath(), 0o755); err != nil {
		t.Fatal(err)
	}
	err := replaceSymlink(defaultPath(), filepath.Join(install_dir, "release", "go1.16.3"))
	if err == nil || !strings.Contains(err.Error(), "拒绝覆盖") {
		t.Fatalf("replaceSymlink() = %v, 期望拒绝覆盖真实目录", err)
	}
	if st, statErr := os.Stat(defaultPath()); statErr != nil || !st.IsDir() {
		t.Fatalf("真实目录不应被删除: %v", statErr)
	}
}

func TestClearCacheFunc(t *testing.T) {
	setupInstallDir(t)
	if err := os.MkdirAll(filepath.Join(cachePath(), "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachePath("a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := clearCacheFunc(&out); err != nil {
		t.Fatalf("clearCacheFunc() 出错: %v", err)
	}
	entries, err := os.ReadDir(cachePath())
	if err != nil {
		t.Fatalf("缓存目录应保留: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("缓存目录应为空，实际有 %d 项", len(entries))
	}
	if !strings.Contains(out.String(), "缓存已清空") {
		t.Fatalf("输出 = %q", out.String())
	}
}

func TestDownloadFileAndCache(t *testing.T) {
	setupInstallDir(t)
	content := []byte("archive-content")
	var requests int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&requests, 1)
		_, _ = w.Write(content)
	}))
	t.Cleanup(srv.Close)
	source_list = []string{srv.URL}

	info := versiontag.VersionInfo{
		Filename: "go1.16.3.linux-amd64.tar.gz",
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
		Sha256:   sha256Hex(content),
		Size:     int64(len(content)),
		Kind:     "archive",
	}
	if err := downloadFile(info, io.Discard); err != nil {
		t.Fatalf("downloadFile() 出错: %v", err)
	}
	if got := readFile(t, cachePath(info.Filename)); got != string(content) {
		t.Fatalf("缓存内容 = %q", got)
	}

	// 第二次应命中缓存，不再发起请求。
	if err := downloadFile(info, io.Discard); err != nil {
		t.Fatalf("downloadFile() 第二次出错: %v", err)
	}
	if got := atomic.LoadInt32(&requests); got != 1 {
		t.Fatalf("请求次数 = %d, 期望 1（命中缓存）", got)
	}
}

func TestDownloadFileFallbackSource(t *testing.T) {
	setupInstallDir(t)
	content := []byte("content-from-second-mirror")

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "mirror down", http.StatusInternalServerError)
	}))
	t.Cleanup(bad.Close)
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(content)
	}))
	t.Cleanup(good.Close)
	source_list = []string{bad.URL, good.URL}

	info := versiontag.VersionInfo{
		Filename: "go1.16.3.linux-amd64.tar.gz",
		Sha256:   sha256Hex(content),
		Size:     int64(len(content)),
		Kind:     "archive",
	}
	if err := downloadFile(info, io.Discard); err != nil {
		t.Fatalf("downloadFile() 出错: %v", err)
	}
	if got := readFile(t, cachePath(info.Filename)); got != string(content) {
		t.Fatalf("缓存内容 = %q", got)
	}
}

func TestDownloadFileChecksumMismatch(t *testing.T) {
	setupInstallDir(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("tampered"))
	}))
	t.Cleanup(srv.Close)
	source_list = []string{srv.URL}

	info := versiontag.VersionInfo{
		Filename: "go1.16.3.linux-amd64.tar.gz",
		Sha256:   strings.Repeat("0", 64),
		Kind:     "archive",
	}
	err := downloadFile(info, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "sha256") {
		t.Fatalf("downloadFile() = %v, 期望 sha256 校验失败", err)
	}
	if _, statErr := os.Stat(cachePath(info.Filename)); !os.IsNotExist(statErr) {
		t.Fatalf("校验失败的文件不应保留，Stat 返回 %v", statErr)
	}
}

func TestDownloadFileNoSources(t *testing.T) {
	setupInstallDir(t)
	source_list = nil
	err := downloadFile(versiontag.VersionInfo{Filename: "go1.16.3.linux-amd64.tar.gz"}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "没有可用的下载源") {
		t.Fatalf("downloadFile() = %v", err)
	}
}

func TestDownloadFileEmptyFilename(t *testing.T) {
	setupInstallDir(t)
	if err := downloadFile(versiontag.VersionInfo{}, io.Discard); err == nil {
		t.Fatal("空文件名应返回错误")
	}
}
