package internal

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestInitInstallDirEnvOverride(t *testing.T) {
	preserveGlobals(t)
	want := filepath.Join(t.TempDir(), "custom")
	t.Setenv(envInstallDir, want)
	if err := initInstallDir(); err != nil {
		t.Fatalf("initInstallDir() 出错: %v", err)
	}
	if install_dir != want {
		t.Fatalf("install_dir = %q, 期望 %q", install_dir, want)
	}
}

func TestInitInstallDirDefault(t *testing.T) {
	preserveGlobals(t)
	t.Setenv(envInstallDir, "")
	ucd, err := os.UserCacheDir()
	if err != nil {
		t.Fatalf("获取用户缓存目录失败: %v", err)
	}
	if err := initInstallDir(); err != nil {
		t.Fatalf("initInstallDir() 出错: %v", err)
	}
	want := filepath.Join(ucd, "govenpick")
	if install_dir != want {
		t.Fatalf("install_dir = %q, 期望 %q", install_dir, want)
	}
}

func TestInitSourceListDefaults(t *testing.T) {
	preserveGlobals(t)
	t.Setenv(envSourceConfigFile, "")
	if err := initSourceList(); err != nil {
		t.Fatalf("initSourceList() 出错: %v", err)
	}
	if !reflect.DeepEqual(source_list, defaultSourceList) {
		t.Fatalf("source_list = %v, 期望 %v", source_list, defaultSourceList)
	}
}

func TestInitSourceListFromConfigFile(t *testing.T) {
	preserveGlobals(t)
	cfg := filepath.Join(t.TempDir(), "sources.txt")
	content := strings.Join([]string{
		"https://example.com/go/",
		"",
		"# 注释行会被忽略",
		"https://mirror.nju.edu.cn/golang", // 与内置源重复（仅结尾斜杠不同）
		"https://example.com/go",           // 与第一行重复
		"  https://example.com/other  ",
	}, "\n")
	if err := os.WriteFile(cfg, []byte(content), 0o644); err != nil {
		t.Fatalf("写入配置文件失败: %v", err)
	}
	t.Setenv(envSourceConfigFile, cfg)
	if err := initSourceList(); err != nil {
		t.Fatalf("initSourceList() 出错: %v", err)
	}

	want := append(append([]string(nil), defaultSourceList...),
		"https://example.com/go/",
		"https://example.com/other",
	)
	if !reflect.DeepEqual(source_list, want) {
		t.Fatalf("source_list = %v, 期望 %v", source_list, want)
	}
}

func TestInitSourceListMissingConfigFile(t *testing.T) {
	preserveGlobals(t)
	t.Setenv(envSourceConfigFile, filepath.Join(t.TempDir(), "not-exist.txt"))
	if err := initSourceList(); err != nil {
		t.Fatalf("配置文件不存在时不应报错: %v", err)
	}
	if !reflect.DeepEqual(source_list, defaultSourceList) {
		t.Fatalf("source_list = %v, 期望默认源 %v", source_list, defaultSourceList)
	}
}

func TestAddSource(t *testing.T) {
	sources := []string{"https://a.example.com/golang/"}
	sources = addSource(sources, "")
	sources = addSource(sources, "   ")
	sources = addSource(sources, "# comment")
	sources = addSource(sources, "https://a.example.com/golang")
	sources = addSource(sources, "https://b.example.com/golang/")
	want := []string{"https://a.example.com/golang/", "https://b.example.com/golang/"}
	if !reflect.DeepEqual(sources, want) {
		t.Fatalf("addSource 结果 = %v, 期望 %v", sources, want)
	}
}

func TestRunEnv(t *testing.T) {
	dir := setupInstallDir(t)
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")

	var stdout, stderr bytes.Buffer
	if err := run([]string{"-env"}, &stdout, &stderr); err != nil {
		t.Fatalf("run(-env) 出错: %v", err)
	}
	want := runtime.GOOS + "\n" + runtime.GOARCH + "\n" + appVersion + "\n" +
		"GOENVPICK_INSTALL_DIR=" + dir + "\n" +
		"GOENVPICK_SOURCE_CONFIG_FILE=\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, 期望 %q", stdout.String(), want)
	}
}

func TestRunNoArgsPrintsUsage(t *testing.T) {
	dir := setupInstallDir(t)
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")

	var stdout, stderr bytes.Buffer
	if err := run(nil, &stdout, &stderr); err != nil {
		t.Fatalf("run() 出错: %v", err)
	}
	if !strings.Contains(stderr.String(), "用法") {
		t.Fatalf("stderr 应包含用法说明，实际为 %q", stderr.String())
	}
}

func TestRunHelp(t *testing.T) {
	dir := setupInstallDir(t)
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")

	var stdout, stderr bytes.Buffer
	if err := run([]string{"-h"}, &stdout, &stderr); err != nil {
		t.Fatalf("run(-h) 出错: %v", err)
	}
	if !strings.Contains(stderr.String(), "用法") {
		t.Fatalf("stderr 应包含用法说明，实际为 %q", stderr.String())
	}
}

func TestRunUnknownFlag(t *testing.T) {
	dir := setupInstallDir(t)
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")

	var stdout, stderr bytes.Buffer
	if err := run([]string{"-nope"}, &stdout, &stderr); err == nil {
		t.Fatal("未知参数应返回错误")
	}
}

func TestRunUnknownPositionalArg(t *testing.T) {
	dir := setupInstallDir(t)
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")

	var stdout, stderr bytes.Buffer
	err := run([]string{"foo"}, &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "未知参数") {
		t.Fatalf("run(foo) = %v, 期望未知参数错误", err)
	}
}

func TestRunLs(t *testing.T) {
	dir := setupInstallDir(t)
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")
	if err := os.MkdirAll(releasePath("go1.16.3"), 0o755); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if err := run([]string{"-ls"}, &stdout, &stderr); err != nil {
		t.Fatalf("run(-ls) 出错: %v", err)
	}
	if !strings.Contains(stdout.String(), "go1.16.3") {
		t.Fatalf("stdout 应包含 go1.16.3，实际为 %q", stdout.String())
	}
}

func TestRunLsRemote(t *testing.T) {
	dir := setupInstallDir(t)
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"version":"go1.21.0","stable":true,"files":[]},{"version":"go1.20.0","stable":true,"files":[]}]`))
	}))
	t.Cleanup(srv.Close)
	listRemoteURL = srv.URL

	var stdout, stderr bytes.Buffer
	if err := run([]string{"-ls-remote"}, &stdout, &stderr); err != nil {
		t.Fatalf("run(-ls-remote) 出错: %v", err)
	}
	if stdout.String() != "获取中\ngo1.20.0\ngo1.21.0\nok\n" {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunClear(t *testing.T) {
	dir := setupInstallDir(t)
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")
	if err := os.MkdirAll(cachePath(), 0o755); err != nil {
		t.Fatal(err)
	}
	cached := cachePath("go1.16.3.linux-amd64.tar.gz")
	if err := os.WriteFile(cached, []byte("cached"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if err := run([]string{"-clear"}, &stdout, &stderr); err != nil {
		t.Fatalf("run(-clear) 出错: %v", err)
	}
	if _, err := os.Stat(cached); !os.IsNotExist(err) {
		t.Fatalf("缓存文件应被删除，Stat 返回 %v", err)
	}
	if _, err := os.Stat(cachePath()); err != nil {
		t.Fatalf("缓存目录应保留: %v", err)
	}
}
