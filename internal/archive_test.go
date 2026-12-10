package internal

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestArchiveEntryPath(t *testing.T) {
	tests := []struct {
		name    string
		want    string
		wantOK  bool
		wantErr bool
	}{
		{"go/bin/go", "bin/go", true, false},
		{"./go/bin/go", "bin/go", true, false},
		{"/go/bin/go", "bin/go", true, false},
		{"go/", "", false, false},
		{"go", "", false, false},
		{"plain.txt", "plain.txt", true, false},
		{"go/../evil", "", false, true},
		{"../evil", "", false, true},
		{"go/../../evil", "", false, true},
	}
	for _, tt := range tests {
		got, ok, err := archiveEntryPath(tt.name)
		if (err != nil) != tt.wantErr {
			t.Errorf("archiveEntryPath(%q) err = %v, wantErr %v", tt.name, err, tt.wantErr)
			continue
		}
		if tt.wantErr {
			continue
		}
		if ok != tt.wantOK || got != tt.want {
			t.Errorf("archiveEntryPath(%q) = (%q, %v), 期望 (%q, %v)", tt.name, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestExtractTarGz(t *testing.T) {
	dir := t.TempDir()
	archive := makeTarGz(t, map[string]string{
		"go/bin/go":  "fake-go",
		"go/VERSION": "go1.16.3",
	})
	archivePath := filepath.Join(dir, "go1.16.3.tar.gz")
	if err := os.WriteFile(archivePath, archive, 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(dir, "out")
	if err := extractArchive(archivePath, dest); err != nil {
		t.Fatalf("extractArchive() 出错: %v", err)
	}
	if got := readFile(t, filepath.Join(dest, "bin", "go")); got != "fake-go" {
		t.Fatalf("bin/go = %q", got)
	}
	if got := readFile(t, filepath.Join(dest, "VERSION")); got != "go1.16.3" {
		t.Fatalf("VERSION = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dest, "go")); !os.IsNotExist(err) {
		t.Fatalf("顶层 go 目录应被去掉，Stat 返回 %v", err)
	}
}

func TestExtractZip(t *testing.T) {
	dir := t.TempDir()
	archive := makeZip(t, map[string]string{
		"go/bin/go":  "fake-go",
		"go/VERSION": "go1.16.3",
	})
	archivePath := filepath.Join(dir, "go1.16.3.zip")
	if err := os.WriteFile(archivePath, archive, 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(dir, "out")
	if err := extractArchive(archivePath, dest); err != nil {
		t.Fatalf("extractArchive() 出错: %v", err)
	}
	if got := readFile(t, filepath.Join(dest, "bin", "go")); got != "fake-go" {
		t.Fatalf("bin/go = %q", got)
	}
	if runtime.GOOS != "windows" {
		st, err := os.Stat(filepath.Join(dest, "bin", "go"))
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm()&0o111 == 0 {
			t.Fatalf("解压后的文件应保留可执行权限，实际为 %v", st.Mode())
		}
	}
}

func TestExtractUnsupportedFormat(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "go1.16.3.tar.xz")
	if err := os.WriteFile(archivePath, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := extractArchive(archivePath, filepath.Join(dir, "out"))
	if err == nil || !strings.Contains(err.Error(), "不支持的安装包格式") {
		t.Fatalf("extractArchive() = %v", err)
	}
}

func TestExtractInvalidTarGz(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "go1.16.3.tar.gz")
	if err := os.WriteFile(archivePath, []byte("not a gzip file"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := extractArchive(archivePath, filepath.Join(dir, "out")); err == nil {
		t.Fatal("非法 gzip 数据应返回错误")
	}
}

func TestExtractRejectsTarTraversal(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "evil.tar.gz")
	if err := os.WriteFile(archivePath, makeTarGz(t, map[string]string{"../evil.txt": "evil"}), 0o644); err != nil {
		t.Fatal(err)
	}

	err := extractArchive(archivePath, filepath.Join(dir, "out"))
	if err == nil || !strings.Contains(err.Error(), "非法路径") {
		t.Fatalf("extractArchive() = %v, 期望拒绝路径穿越", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "evil.txt")); !os.IsNotExist(statErr) {
		t.Fatalf("不应在解压目录之外写入文件，Stat 返回 %v", statErr)
	}
}

func TestExtractRejectsZipTraversal(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "evil.zip")
	if err := os.WriteFile(archivePath, makeZip(t, map[string]string{"../evil.txt": "evil"}), 0o644); err != nil {
		t.Fatal(err)
	}

	err := extractArchive(archivePath, filepath.Join(dir, "out"))
	if err == nil || !strings.Contains(err.Error(), "非法路径") {
		t.Fatalf("extractArchive() = %v, 期望拒绝路径穿越", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "evil.txt")); !os.IsNotExist(statErr) {
		t.Fatalf("不应在解压目录之外写入文件，Stat 返回 %v", statErr)
	}
}
