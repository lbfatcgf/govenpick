package internal

import (
	"io"
	"os"
	"reflect"
	"runtime"
	"testing"
)

func TestInitEnv(t *testing.T) {
	preserveGlobals(t)
	dir := t.TempDir()
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")

	if err := initEnv(); err != nil {
		t.Fatalf("initEnv() 出错: %v", err)
	}
	if install_dir != dir {
		t.Fatalf("install_dir = %q, 期望 %q", install_dir, dir)
	}
	if !reflect.DeepEqual(source_list, defaultSourceList) {
		t.Fatalf("source_list = %v, 期望默认源", source_list)
	}
}

func TestRunEntry(t *testing.T) {
	dir := setupInstallDir(t)
	t.Setenv(envInstallDir, dir)
	t.Setenv(envSourceConfigFile, "")

	oldArgs := os.Args
	oldStdout := os.Stdout
	t.Cleanup(func() {
		os.Args = oldArgs
		os.Stdout = oldStdout
	})
	os.Args = []string{"govenpick", "-env"}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("创建管道失败: %v", err)
	}
	os.Stdout = w
	Run()
	if err := w.Close(); err != nil {
		t.Fatalf("关闭管道失败: %v", err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("读取输出失败: %v", err)
	}
	r.Close()

	want := runtime.GOOS + "\n" + runtime.GOARCH + "\n" + appVersion + "\n" +
		"GOENVPICK_INSTALL_DIR=" + dir + "\n" +
		"GOENVPICK_SOURCE_CONFIG_FILE=\n"
	if string(data) != want {
		t.Fatalf("Run() 输出 = %q, 期望 %q", string(data), want)
	}
}
