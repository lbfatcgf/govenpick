// Package versiontag 定义 Go 官方版本列表的数据结构及相关的工具函数。
package versiontag

import (
	"regexp"
	"strconv"
	"strings"
)

// VersionTagElement 对应 https://go.dev/dl/?mode=json&include=all 返回的单个版本。
type VersionTagElement struct {
	Version string        `json:"version"`
	Stable  bool          `json:"stable"`
	Files   []VersionInfo `json:"files"`
}

// VersionInfo 对应某个版本下某个平台的安装包。
type VersionInfo struct {
	Filename string `json:"filename"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Version  string `json:"version"`
	Sha256   string `json:"sha256"`
	Size     int64  `json:"size"`
	Kind     string `json:"kind"`
}

// versionPattern 匹配 go1.16.3、go1.21.0、go1.21rc2 等版本号。
var versionPattern = regexp.MustCompile(`^go[0-9]+([a-z]+[0-9]+)?(\.[0-9]+([a-z]+[0-9]+)?)*$`)

// PrintInfo 返回安装包适用的平台信息，格式为 "os/arch"。
// 当 OS 或 Arch 缺失时返回能表示的部分，二者都为空时返回空字符串。
func (v VersionInfo) PrintInfo() string {
	switch {
	case v.OS == "" && v.Arch == "":
		return ""
	case v.OS == "":
		return v.Arch
	case v.Arch == "":
		return v.OS
	default:
		return v.OS + "/" + v.Arch
	}
}

// DownloadUrl 返回安装包在 host 源上的下载地址。
// host 末尾的 "/" 会被忽略；host 或 Filename 为空时返回空字符串。
func (v VersionInfo) DownloadUrl(host string) string {
	host = strings.TrimSpace(host)
	filename := strings.TrimSpace(v.Filename)
	if host == "" || filename == "" {
		return ""
	}
	return strings.TrimRight(host, "/") + "/" + strings.TrimLeft(filename, "/")
}

// NormalizeVersion 将版本号规范为带 go 前缀的小写形式，
// 例如 "1.16.3"、"Go1.16.3" 都会被规范为 "go1.16.3"。
func NormalizeVersion(version string) string {
	version = strings.TrimSpace(version)
	if version == "" {
		return ""
	}
	if len(version) >= 2 && strings.EqualFold(version[:2], "go") {
		return "go" + version[2:]
	}
	return "go" + version
}

// IsValidVersion 判断版本号是否为合法的 Go 版本号（允许省略 go 前缀）。
func IsValidVersion(version string) bool {
	return versionPattern.MatchString(NormalizeVersion(version))
}

// FindVersion 在版本列表中查找指定版本，忽略 go 前缀与大小写。
func FindVersion(list []VersionTagElement, version string) (VersionTagElement, bool) {
	want := NormalizeVersion(version)
	if want == "" {
		return VersionTagElement{}, false
	}
	for _, elem := range list {
		if NormalizeVersion(elem.Version) == want {
			return elem, true
		}
	}
	return VersionTagElement{}, false
}

// FindFile 返回适用于 osName/arch 的安装包，优先返回 kind 为 archive 的压缩包。
func (e VersionTagElement) FindFile(osName, arch string) (VersionInfo, bool) {
	var fallback VersionInfo
	found := false
	for _, file := range e.Files {
		if file.OS != osName || file.Arch != arch {
			continue
		}
		if file.Kind == "archive" {
			return file, true
		}
		if !found {
			fallback, found = file, true
		}
	}
	return fallback, found
}

// CompareVersion 比较两个版本号，a 小于 b 返回 -1，相等返回 0，大于返回 1。
// 只比较数字部分，因此 go1.21rc2 与 go1.21.0 视为相等。
func CompareVersion(a, b string) int {
	an, bn := versionNumbers(a), versionNumbers(b)
	for i := 0; i < len(an) || i < len(bn); i++ {
		var x, y int
		if i < len(an) {
			x = an[i]
		}
		if i < len(bn) {
			y = bn[i]
		}
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
	}
	return 0
}

// versionNumbers 提取版本号中的数字，例如 "go1.21rc2" -> [1 21 2]。
func versionNumbers(version string) []int {
	version = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(version)), "go")
	parts := strings.Split(version, ".")
	nums := make([]int, len(parts))
	for i, part := range parts {
		digits := part
		for j := 0; j < len(part); j++ {
			if part[j] < '0' || part[j] > '9' {
				digits = part[:j]
				break
			}
		}
		n, _ := strconv.Atoi(digits)
		nums[i] = n
	}
	return nums
}
