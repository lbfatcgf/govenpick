package versiontag

import "testing"

func TestVersionInfoPrintInfo(t *testing.T) {
	tests := []struct {
		name string
		info VersionInfo
		want string
	}{
		{"os 和 arch 都有", VersionInfo{OS: "linux", Arch: "amd64"}, "linux/amd64"},
		{"只有 os", VersionInfo{OS: "windows"}, "windows"},
		{"只有 arch", VersionInfo{Arch: "arm64"}, "arm64"},
		{"都为空", VersionInfo{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.info.PrintInfo(); got != tt.want {
				t.Fatalf("PrintInfo() = %q, 期望 %q", got, tt.want)
			}
		})
	}
}

func TestVersionInfoDownloadUrl(t *testing.T) {
	info := VersionInfo{Filename: "go1.21.0.linux-amd64.tar.gz"}
	tests := []struct {
		name string
		info VersionInfo
		host string
		want string
	}{
		{"带结尾斜杠", info, "https://mirror.example.com/golang/", "https://mirror.example.com/golang/go1.21.0.linux-amd64.tar.gz"},
		{"不带结尾斜杠", info, "https://mirror.example.com/golang", "https://mirror.example.com/golang/go1.21.0.linux-amd64.tar.gz"},
		{"host 前后有空格", info, "  https://mirror.example.com/golang/  ", "https://mirror.example.com/golang/go1.21.0.linux-amd64.tar.gz"},
		{"host 为空", info, "", ""},
		{"文件名为空", VersionInfo{}, "https://mirror.example.com/golang/", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.info.DownloadUrl(tt.host); got != tt.want {
				t.Fatalf("DownloadUrl() = %q, 期望 %q", got, tt.want)
			}
		})
	}
}

func TestNormalizeVersion(t *testing.T) {
	tests := []struct{ in, want string }{
		{"go1.16.3", "go1.16.3"},
		{"1.16.3", "go1.16.3"},
		{" Go1.21.0 ", "go1.21.0"},
		{"GO1.21rc2", "go1.21rc2"},
		{"", ""},
		{"   ", ""},
	}
	for _, tt := range tests {
		if got := NormalizeVersion(tt.in); got != tt.want {
			t.Errorf("NormalizeVersion(%q) = %q, 期望 %q", tt.in, got, tt.want)
		}
	}
}

func TestIsValidVersion(t *testing.T) {
	valid := []string{"go1.16.3", "1.16.3", "go1.21.0", "go1.21rc2", "go1.20.5"}
	for _, version := range valid {
		if !IsValidVersion(version) {
			t.Errorf("IsValidVersion(%q) = false, 期望 true", version)
		}
	}
	invalid := []string{"", "go", "goabc", "1.16.3/../evil", "../../etc", "go1..2"}
	for _, version := range invalid {
		if IsValidVersion(version) {
			t.Errorf("IsValidVersion(%q) = true, 期望 false", version)
		}
	}
}

func TestFindVersion(t *testing.T) {
	list := []VersionTagElement{
		{Version: "go1.21.0"},
		{Version: "go1.16.3"},
	}
	if elem, ok := FindVersion(list, "1.16.3"); !ok || elem.Version != "go1.16.3" {
		t.Fatalf("FindVersion(1.16.3) = %+v, %v", elem, ok)
	}
	if elem, ok := FindVersion(list, "GO1.21.0"); !ok || elem.Version != "go1.21.0" {
		t.Fatalf("FindVersion(GO1.21.0) = %+v, %v", elem, ok)
	}
	if _, ok := FindVersion(list, "go1.17"); ok {
		t.Fatal("FindVersion 不应找到不存在的版本")
	}
	if _, ok := FindVersion(list, ""); ok {
		t.Fatal("FindVersion 空版本号应返回 false")
	}
}

func TestVersionTagElementFindFile(t *testing.T) {
	elem := VersionTagElement{
		Files: []VersionInfo{
			{Filename: "go1.21.0.linux-amd64.tar.gz", OS: "linux", Arch: "amd64", Kind: "archive"},
			{Filename: "go1.21.0.windows-amd64.msi", OS: "windows", Arch: "amd64", Kind: "installer"},
			{Filename: "go1.21.0.darwin-arm64.pkg", OS: "darwin", Arch: "arm64", Kind: "installer"},
		},
	}
	if got, ok := elem.FindFile("linux", "amd64"); !ok || got.Filename != "go1.21.0.linux-amd64.tar.gz" {
		t.Fatalf("FindFile(linux, amd64) = %+v, %v", got, ok)
	}
	if got, ok := elem.FindFile("windows", "amd64"); !ok || got.Kind != "installer" {
		t.Fatalf("FindFile 应返回非 archive 的兜底项: %+v, %v", got, ok)
	}
	if _, ok := elem.FindFile("linux", "arm64"); ok {
		t.Fatal("FindFile 不应返回不存在的平台")
	}

	preferArchive := VersionTagElement{Files: []VersionInfo{
		{Filename: "installer", OS: "linux", Arch: "amd64", Kind: "installer"},
		{Filename: "archive", OS: "linux", Arch: "amd64", Kind: "archive"},
	}}
	if got, _ := preferArchive.FindFile("linux", "amd64"); got.Filename != "archive" {
		t.Fatalf("FindFile 应优先返回 archive，实际为 %+v", got)
	}
}

func TestCompareVersion(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"go1.9.7", "go1.16.3", -1},
		{"go1.16.3", "go1.16.3", 0},
		{"go1.21.0", "go1.16.3", 1},
		{"go1.21rc2", "go1.21.0", 0},
		{"1.20.5", "go1.20.10", -1},
	}
	for _, tt := range tests {
		if got := CompareVersion(tt.a, tt.b); got != tt.want {
			t.Errorf("CompareVersion(%q, %q) = %d, 期望 %d", tt.a, tt.b, got, tt.want)
		}
	}
}
