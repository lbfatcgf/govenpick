package internal

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	// envInstallDir 用于覆盖默认安装目录。
	envInstallDir = "GOENVPICK_INSTALL_DIR"
	// envSourceConfigFile 用于指定额外的下载源配置文件，文件每行一个源。
	envSourceConfigFile = "GOENVPICK_SOURCE_CONFIG_FILE"
)

// appVersion 是当前版本号，发布时可通过
// -ldflags "-X github.com/lbfatcgf/govenpick/internal.appVersion=v1.2.3" 覆盖。
var appVersion = "v0.0.1"

// defaultSourceList 是内置的下载源。
var defaultSourceList = []string{
	"https://mirrors.hust.edu.cn/golang/",
	"https://mirrors.qlu.edu.cn/golang/",
	"https://mirror.nju.edu.cn/golang/",
}

var (
	// install_dir 下载安装 golang 的目录，默认 os.UserCacheDir()/govenpick。
	install_dir string
	// source_list 下载 go 安装包的源列表。
	source_list []string

	source_config_file string
)

// options 保存命令行参数。
type options struct {
	env        bool
	lsRemote   bool
	ls         bool
	install    string
	uninstall  string
	use        string
	clearCache bool
}

// Run 是 govenpick 的命令行入口。
func Run() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}

// run 解析参数并执行对应命令，参数和输出可注入，便于测试。
func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("govenpick", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var opt options
	fs.BoolVar(&opt.env, "env", false, "打印信息")
	fs.BoolVar(&opt.lsRemote, "ls-remote", false, "列出可下载版本")
	fs.BoolVar(&opt.ls, "ls", false, "列出已经下载版本")
	fs.StringVar(&opt.install, "install", "", "安装指定版本,例如: -install=go1.16.3")
	fs.StringVar(&opt.uninstall, "uninstall", "", "卸载指定版本,例如: -uninstall=go1.16.3")
	fs.StringVar(&opt.use, "use", "", "切换指定版本,例如: -use=go1.16.3")
	fs.BoolVar(&opt.clearCache, "clear", false, "清除缓存")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "govenpick - 跨平台 Go 版本管理工具")
		fmt.Fprintln(stderr, "用法: govenpick [选项]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("未知参数: %s", strings.Join(fs.Args(), " "))
	}

	if err := initEnv(); err != nil {
		return err
	}

	switch {
	case opt.lsRemote:
		fmt.Fprintln(stdout, "获取中")
		list, err := listRemote()
		if err != nil {
			return err
		}
		for i := len(list) - 1; i >= 0; i-- {
			fmt.Fprintln(stdout, list[i].Version)
		}
		fmt.Fprintln(stdout, "ok")
	case opt.env:
		fmt.Fprintln(stdout, runtime.GOOS)
		fmt.Fprintln(stdout, runtime.GOARCH)
		fmt.Fprintln(stdout, appVersion)
		fmt.Fprintf(stdout, "GOENVPICK_INSTALL_DIR=%s\n", install_dir)
		fmt.Fprintf(stdout, "GOENVPICK_SOURCE_CONFIG_FILE=%s\n", source_config_file)
	case opt.ls:
		return lsFunc(stdout)
	case opt.install != "":
		return installFunc(opt.install, stdout)
	case opt.uninstall != "":
		return uninstallFunc(opt.uninstall, stdout)
	case opt.use != "":
		return useFunc(opt.use, stdout)
	case opt.clearCache:
		return clearCacheFunc(stdout)
	default:
		fs.Usage()
	}
	return nil
}

// initEnv 初始化安装目录与下载源列表。
func initEnv() error {
	if err := initInstallDir(); err != nil {
		return err
	}
	return initSourceList()
}

// initInstallDir 初始化 install_dir，GOENVPICK_INSTALL_DIR 优先于默认值。
func initInstallDir() error {
	dir := strings.TrimSpace(os.Getenv(envInstallDir))
	if dir == "" {
		ucd, err := os.UserCacheDir()
		if err != nil {
			return fmt.Errorf("获取默认安装目录失败: %w", err)
		}
		dir = filepath.Join(ucd, "govenpick")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("解析安装目录 %s 失败: %w", dir, err)
	}
	install_dir = filepath.Clean(abs)
	return nil
}

// initSourceList 初始化 source_list：内置源 + GOENVPICK_SOURCE_CONFIG_FILE 中的源。
// 配置文件读取失败时直接跳过，不影响内置源。
func initSourceList() error {
	sources := append([]string(nil), defaultSourceList...)
	cfg := strings.TrimSpace(os.Getenv(envSourceConfigFile))
	source_config_file = cfg
	if cfg != "" {
		if data, err := os.ReadFile(cfg); err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				sources = addSource(sources, line)
			}
		}
	}
	source_list = sources
	return nil
}

// addSource 将一行配置解析为下载源，跳过空行、注释和重复项。
func addSource(sources []string, line string) []string {
	source := strings.TrimSpace(line)
	if source == "" || strings.HasPrefix(source, "#") {
		return sources
	}
	normalized := strings.TrimRight(source, "/")
	if normalized == "" {
		return sources
	}
	for _, existing := range sources {
		if strings.TrimRight(existing, "/") == normalized {
			return sources
		}
	}
	return append(sources, source)
}
