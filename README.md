# govenpick

跨平台（Windows / Linux / macOS）的 Go 版本管理工具。

## 功能

- `-ls-remote` 列出可下载版本
- `-install=go1.21.0` 下载并安装指定版本（SHA256 校验）
- `-ls` 列出已安装版本
- `-use=go1.21.0` 切换默认版本（未安装时自动安装）
- `-uninstall=go1.21.0` 卸载指定版本
- `-clear` 清空下载缓存
- `-env` 打印系统、版本与环境配置信息

安装目录结构：

```
$install_dir/
├── cache/                    # 下载缓存
├── release/
│   └── go1.21.0/             # 解压后的 Go
└── default -> release/go1.21.0
```

把 `$install_dir/default/bin` 加入 `PATH` 后，`go` 命令就会使用当前默认版本。

## 构建

```sh
go build -o gvp .
```

## 使用

```sh
./gvp -ls-remote
./gvp -install=go1.21.0
./gvp -ls
./gvp -use=go1.21.0
./gvp -uninstall=go1.21.0
./gvp -clear
```

版本号可以省略 `go` 前缀，例如 `-install=1.21.0`。

## 发布

推送形如 `vX.Y.Z` 的 tag 会触发 [.github/workflows/release.yml](.github/workflows/release.yml)，其他 tag 不会触发打包：

```sh
git tag v0.0.1
git push origin v0.0.1
```

构建时设置 `CGO_ENABLED=0`，产物如下：

| 系统 | 归档文件 | 二进制 |
| --- | --- | --- |
| Linux | `govenpick_linux_v0.0.1.tar.gz` | `gvp` |
| macOS | `govenpick_macos_v0.0.1.tar.gz` | `gvp` |
| Windows | `govenpick_windows_v0.0.1.zip` | `gvp.exe` |

Release 同时附带 `SHA256SUMS` 校验文件。版本号通过 `-ldflags` 注入，`gvp -env` 会显示 tag 版本。

当前构建目标为 `linux/amd64`、`darwin/amd64`、`windows/amd64`；如需其他架构，可在 workflow 的 matrix 中增加目标并调整归档命名。

## 环境变量

| 变量 | 说明 |
| --- | --- |
| `GOENVPICK_INSTALL_DIR` | 覆盖安装目录，默认 `os.UserCacheDir()/govenpick` |
| `GOENVPICK_SOURCE_CONFIG_FILE` | 额外下载源配置文件路径，每行一个源；`#` 开头为注释，重复的源会自动去重 |

默认下载源：

- https://mirrors.hust.edu.cn/golang/
- https://mirrors.qlu.edu.cn/golang/
- https://mirror.nju.edu.cn/golang/

下载失败时会自动尝试下一个源；已缓存且 SHA256 一致的安装包不会重复下载。

## 测试

```sh
go test ./...
go test -race -cover ./...
```

## 说明

- Windows 上创建符号链接需要权限，程序会自动退回到目录联接（junction）。
- 下载源配置文件读取失败时忽略该文件，继续使用内置源。
- 卸载版本时不会处理 `default` 软链接；需要切换版本时执行 `-use` 即可。
