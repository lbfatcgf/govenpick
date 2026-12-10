package internal

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lbfatcgf/govenpick/internal/versiontag"
)

// preserveGlobals 保存并恢复测试会修改的包级变量。
func preserveGlobals(t *testing.T) {
	t.Helper()
	oldDir := install_dir
	oldSources := source_list
	oldURL := listRemoteURL
	t.Cleanup(func() {
		install_dir = oldDir
		source_list = oldSources
		listRemoteURL = oldURL
	})
}

// setupInstallDir 把 install_dir 指向临时目录，并在测试结束后恢复。
func setupInstallDir(t *testing.T) string {
	t.Helper()
	preserveGlobals(t)
	dir := t.TempDir()
	install_dir = dir
	return dir
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func makeTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		hdr := &tar.Header{
			Name:     name,
			Mode:     0o755,
			Size:     int64(len(content)),
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("写入 tar 头失败: %v", err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatalf("写入 tar 内容失败: %v", err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("关闭 tar 失败: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("关闭 gzip 失败: %v", err)
	}
	return buf.Bytes()
}

func makeZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		hdr := &zip.FileHeader{Name: name, Method: zip.Deflate}
		hdr.SetMode(0o755)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			t.Fatalf("写入 zip 头失败: %v", err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("写入 zip 内容失败: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("关闭 zip 失败: %v", err)
	}
	return buf.Bytes()
}

// testArchiveName 返回当前系统下 Go 官方安装包的命名方式。
func testArchiveName(version string) string {
	if runtime.GOOS == "windows" {
		return fmt.Sprintf("%s.%s-%s.zip", version, runtime.GOOS, runtime.GOARCH)
	}
	return fmt.Sprintf("%s.%s-%s.tar.gz", version, runtime.GOOS, runtime.GOARCH)
}

// testArchiveFor 构造一个包含 go/bin/go 的最小安装包。
func testArchiveFor(t *testing.T, version string) (string, []byte) {
	t.Helper()
	filename := testArchiveName(version)
	files := map[string]string{
		"go/bin/go":  "fake-go-binary",
		"go/VERSION": version,
	}
	if strings.HasSuffix(filename, ".zip") {
		return filename, makeZip(t, files)
	}
	return filename, makeTarGz(t, files)
}

// newVersionServer 模拟 go.dev 版本列表与镜像下载服务。
func newVersionServer(t *testing.T, version string, archive []byte) *httptest.Server {
	t.Helper()
	filename := testArchiveName(version)
	sum := sha256Hex(archive)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/versions.json":
			list := []versiontag.VersionTagElement{{
				Version: version,
				Stable:  true,
				Files: []versiontag.VersionInfo{{
					Filename: filename,
					OS:       runtime.GOOS,
					Arch:     runtime.GOARCH,
					Version:  version,
					Sha256:   sum,
					Size:     int64(len(archive)),
					Kind:     "archive",
				}},
			}}
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(list); err != nil {
				t.Errorf("写入测试版本列表失败: %v", err)
			}
		case "/" + filename:
			if _, err := w.Write(archive); err != nil {
				t.Errorf("写入测试安装包失败: %v", err)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func assertLinkTarget(t *testing.T, link, want string) {
	t.Helper()
	got, err := os.Readlink(link)
	if err != nil {
		t.Skipf("当前系统无法读取软链接 %s: %v", link, err)
	}
	if filepath.Clean(got) != filepath.Clean(want) {
		t.Fatalf("软链接 %s 指向 %s，期望 %s", link, got, want)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取 %s 失败: %v", path, err)
	}
	return string(data)
}
