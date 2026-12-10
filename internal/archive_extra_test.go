package internal

import (
	"archive/tar"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestExtractTarDirectoriesAndModes(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "go1.16.3.tar.gz")
	archive := makeTarGzEntries(t, []tarTestEntry{
		{Name: "go/", Typeflag: tar.TypeDir},
		{Name: "go/bin/", Typeflag: tar.TypeDir},
		{Name: "go/bin/tool", Content: "tool"},
		{Name: "go/bin/readme", Mode: 0o644, Content: "readme"},
	})
	if err := os.WriteFile(archivePath, archive, 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(dir, "out")
	if err := extractArchive(archivePath, dest); err != nil {
		t.Fatalf("extractArchive() 出错: %v", err)
	}
	if got := readFile(t, filepath.Join(dest, "bin", "tool")); got != "tool" {
		t.Fatalf("tool 内容 = %q", got)
	}
	if got := readFile(t, filepath.Join(dest, "bin", "readme")); got != "readme" {
		t.Fatalf("readme 内容 = %q", got)
	}
	if st, err := os.Stat(filepath.Join(dest, "bin")); err != nil || !st.IsDir() {
		t.Fatalf("bin 应为目录: %v", err)
	}
}

func TestExtractTarSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows 创建符号链接通常需要管理员权限")
	}
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "go1.16.3.tar.gz")
	archive := makeTarGzEntries(t, []tarTestEntry{
		{Name: "go/bin/go", Content: "fake-go"},
		{Name: "go/bin/gofmt", Typeflag: tar.TypeSymlink, Linkname: "go"},
	})
	if err := os.WriteFile(archivePath, archive, 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(dir, "out")
	if err := extractArchive(archivePath, dest); err != nil {
		t.Fatalf("extractArchive() 出错: %v", err)
	}
	got, err := os.Readlink(filepath.Join(dest, "bin", "gofmt"))
	if err != nil {
		t.Fatalf("读取软链接失败: %v", err)
	}
	if got != "go" {
		t.Fatalf("软链接指向 %q, 期望 go", got)
	}
}

func TestExtractTarRejectsEscapingSymlink(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "evil.tar.gz")
	archive := makeTarGzEntries(t, []tarTestEntry{
		{Name: "go/escape", Typeflag: tar.TypeSymlink, Linkname: "../../outside"},
	})
	if err := os.WriteFile(archivePath, archive, 0o644); err != nil {
		t.Fatal(err)
	}

	err := extractArchive(archivePath, filepath.Join(dir, "out"))
	if err == nil {
		t.Fatal("越界软链接应返回错误")
	}
}

func TestExtractTarHardlink(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "go1.16.3.tar.gz")
	archive := makeTarGzEntries(t, []tarTestEntry{
		{Name: "go/bin/go", Content: "fake-go"},
		{Name: "go/bin/go-hard", Typeflag: tar.TypeLink, Linkname: "go/bin/go"},
	})
	if err := os.WriteFile(archivePath, archive, 0o644); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(dir, "out")
	if err := extractArchive(archivePath, dest); err != nil {
		t.Fatalf("extractArchive() 出错: %v", err)
	}
	if got := readFile(t, filepath.Join(dest, "bin", "go-hard")); got != "fake-go" {
		t.Fatalf("硬链接内容 = %q", got)
	}
}

func TestExtractZipDirectoryAndSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows 创建符号链接通常需要管理员权限")
	}
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "go1.16.3.zip")
	archive := makeZipEntries(t, []zipTestEntry{
		{Name: "go/bin/", Mode: os.ModeDir | 0o755},
		{Name: "go/bin/go", Mode: 0o755, Content: "fake-go"},
		{Name: "go/bin/gofmt", Mode: os.ModeSymlink | 0o755, Content: "go"},
	})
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
	got, err := os.Readlink(filepath.Join(dest, "bin", "gofmt"))
	if err != nil {
		t.Fatalf("读取软链接失败: %v", err)
	}
	if got != "go" {
		t.Fatalf("软链接指向 %q, 期望 go", got)
	}
}

func TestExtractZipRejectsEscapingSymlink(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "evil.zip")
	archive := makeZipEntries(t, []zipTestEntry{
		{Name: "go/escape", Mode: os.ModeSymlink | 0o755, Content: "../../outside"},
	})
	if err := os.WriteFile(archivePath, archive, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := extractArchive(archivePath, filepath.Join(dir, "out")); err == nil {
		t.Fatal("越界软链接应返回错误")
	}
}
