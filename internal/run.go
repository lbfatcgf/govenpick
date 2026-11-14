package internal

import (
	"flag"
	"fmt"
	"runtime"
)

var (
	configPath string
	version    bool
	lsRemote   bool
	ls         bool
	install    string
	uninstall  string
	clearCache bool
)

func Run() {
	flag.StringVar(&configPath, "confp", "", "指定配置文件,例如: -confp=/home/xxx/.gvp/config.yaml")
	flag.BoolVar(&version, "v", false, "版本号")
	flag.BoolVar(&lsRemote, "ls-remote", false, "列出可下载版本")
	flag.BoolVar(&ls, "ls", false, "列出已经下载版本")
	flag.StringVar(&install, "install", "", "安装指定版本,例如: -install=go1.16.3")
	flag.StringVar(&uninstall, "uninstall", "", "卸载指定版本,例如: -uninstall=go1.16.3")
	flag.BoolVar(&clearCache, "clear", false, "清除缓存")
	flag.Parse()
	if version {
		fmt.Println(runtime.GOOS)
		fmt.Println(runtime.GOARCH)
		fmt.Println("v0.0.1")
		return
	}
	if lsRemote {
		listRemote()
		return
	}
	if ls {

	}
	if install != "" {
		return
	}
	if uninstall != "" {
		return
	}
	if clearCache {
		return
	}
	// 获取配置文件
	// 从配置文件加载配置
}
