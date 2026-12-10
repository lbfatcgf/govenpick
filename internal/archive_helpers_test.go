package internal

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"testing"
)

// tarTestEntry 描述一个测试用 tar 条目。
type tarTestEntry struct {
	Name     string
	Linkname string
	Typeflag byte
	Mode     int64
	Content  string
}

// makeTarGzEntries 按给定条目构造 tar.gz 数据。
func makeTarGzEntries(t *testing.T, entries []tarTestEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, entry := range entries {
		hdr := &tar.Header{
			Name:     entry.Name,
			Mode:     entry.Mode,
			Linkname: entry.Linkname,
			Typeflag: entry.Typeflag,
		}
		if hdr.Typeflag == 0 {
			hdr.Typeflag = tar.TypeReg
		}
		if hdr.Typeflag == tar.TypeReg || hdr.Typeflag == tar.TypeRegA {
			hdr.Size = int64(len(entry.Content))
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("写入 tar 头失败: %v", err)
		}
		if hdr.Size > 0 {
			if _, err := tw.Write([]byte(entry.Content)); err != nil {
				t.Fatalf("写入 tar 内容失败: %v", err)
			}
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

// zipTestEntry 描述一个测试用 zip 条目。
type zipTestEntry struct {
	Name    string
	Mode    os.FileMode
	Content string
}

// makeZipEntries 按给定条目构造 zip 数据。
func makeZipEntries(t *testing.T, entries []zipTestEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, entry := range entries {
		hdr := &zip.FileHeader{Name: entry.Name, Method: zip.Deflate}
		hdr.SetMode(entry.Mode)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			t.Fatalf("写入 zip 头失败: %v", err)
		}
		if entry.Content != "" {
			if _, err := w.Write([]byte(entry.Content)); err != nil {
				t.Fatalf("写入 zip 内容失败: %v", err)
			}
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("关闭 zip 失败: %v", err)
	}
	return buf.Bytes()
}
