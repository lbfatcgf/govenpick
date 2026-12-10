package internal

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/lbfatcgf/govenpick/internal/versiontag"
)

func TestListLocalReadError(t *testing.T) {
	setupInstallDir(t)
	if err := os.MkdirAll(install_dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(releasePath(), []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := listLocal(); err == nil {
		t.Fatal("release 不是目录时应返回错误")
	}
}

func TestLsFuncReadError(t *testing.T) {
	setupInstallDir(t)
	if err := os.MkdirAll(install_dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(releasePath(), []byte("not a dir"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := lsFunc(io.Discard); err == nil {
		t.Fatal("release 不是目录时 lsFunc 应返回错误")
	}
}

func TestInstallArchiveMissingArchive(t *testing.T) {
	setupInstallDir(t)
	err := installArchive(versiontag.VersionInfo{Filename: "go1.16.3.tar.gz"}, "go1.16.3", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "安装包不存在") {
		t.Fatalf("installArchive() = %v", err)
	}
}

func TestInstallArchiveCorruptArchive(t *testing.T) {
	setupInstallDir(t)
	filename := "go1.16.3.tar.gz"
	if err := os.MkdirAll(cachePath(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachePath(filename), []byte("not an archive"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := installArchive(versiontag.VersionInfo{Filename: filename}, "go1.16.3", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "解压") {
		t.Fatalf("installArchive() = %v", err)
	}
}

func TestInstallFuncRemoteError(t *testing.T) {
	setupInstallDir(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	err := installFunc("go1.16.3", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "请求版本列表失败") {
		t.Fatalf("installFunc() = %v", err)
	}
}

func TestInstallFuncCorruptDownload(t *testing.T) {
	setupInstallDir(t)
	version := "go1.16.3"
	srv := newVersionServer(t, version, []byte("not an archive"))
	listRemoteURL = srv.URL + "/versions.json"
	source_list = []string{srv.URL}

	err := installFunc(version, io.Discard)
	if err == nil {
		t.Fatal("损坏的安装包应返回错误")
	}
	if isInstalled(version) {
		t.Fatal("安装失败时不应留下版本目录")
	}
}

func TestUseFuncInstallFailure(t *testing.T) {
	setupInstallDir(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	if err := useFunc("go1.16.3", io.Discard); err == nil {
		t.Fatal("安装失败时 useFunc 应返回错误")
	}
}

func TestDownloadFileConnectionFallback(t *testing.T) {
	setupInstallDir(t)
	content := []byte("from-second-source")

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	badURL := bad.URL
	bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(content)
	}))
	t.Cleanup(good.Close)

	source_list = []string{badURL, good.URL}
	info := versiontag.VersionInfo{
		Filename: "go1.16.3.linux-amd64.tar.gz",
		Sha256:   sha256Hex(content),
		Kind:     "archive",
	}
	if err := downloadFile(info, io.Discard); err != nil {
		t.Fatalf("downloadFile() 出错: %v", err)
	}
	if got := readFile(t, cachePath(info.Filename)); got != string(content) {
		t.Fatalf("缓存内容 = %q", got)
	}
}

func TestDownloadFileNoUsableLink(t *testing.T) {
	setupInstallDir(t)
	source_list = []string{""}
	err := downloadFile(versiontag.VersionInfo{Filename: "go1.16.3.linux-amd64.tar.gz"}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "没有可用的下载链接") {
		t.Fatalf("downloadFile() = %v", err)
	}
}

func TestHashFileError(t *testing.T) {
	setupInstallDir(t)
	if _, err := hashFile(cachePath("missing")); err == nil {
		t.Fatal("文件不存在时 hashFile 应返回错误")
	}
}
