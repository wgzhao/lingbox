<p align="center">
  <img src="docs/logo.png" alt="lingbox logo" width="128">
</p>

<h1 align="center">lingbox</h1>

<p align="center">玲珑盒，一款离线优先的开发者工具集。</p>

<p align="center">
  <a href="https://github.com/wgzhao/lingbox/releases/latest"><img src="https://img.shields.io/github/v/release/wgzhao/lingbox" alt="Latest Release"></a>
  <a href="https://github.com/wgzhao/lingbox/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/wgzhao/lingbox/ci.yml?label=CI" alt="CI"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/github/go-mod/go-version/wgzhao/lingbox" alt="Go Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/wgzhao/lingbox" alt="License"></a>
  <a href="https://github.com/wgzhao/lingbox/releases"><img src="https://img.shields.io/github/downloads/wgzhao/lingbox/total" alt="Downloads"></a>
</p>

<p align="center"><a href="README_en.md">English Documentation</a> · <a href="docs/commands.md">完整命令手册</a></p>

## 安装

### Homebrew（macOS / Linux）

```bash
brew tap wgzhao/tap
brew install lingbox
```

### 脚本安装（macOS / Linux）

自动检测系统与架构，下载最新预编译二进制（无需 Go）：

```bash
curl -fsSL https://raw.githubusercontent.com/wgzhao/lingbox/master/install.sh | bash
```

可用 `--install-dir <dir>`（或环境变量 `LINGBOX_INSTALL_DIR`）指定安装目录，
或用 `LINGBOX_VERSION`（如 `LINGBOX_VERSION=0.5.0`）固定版本。下载后按
release 摘要校验 SHA-256。安装脚本还会自动为你的 shell 配置 `lb` 别名和
Tab 补全（设置 `LINGBOX_NO_SHELL_SETUP=1` 可跳过）。

### 源码安装

需要 [Go](https://go.dev/dl/) 1.26 或更高版本，参见下方 [构建](#构建)。

使用 Homebrew 或源码安装时，执行一次 `lingbox shell install` 即可添加 `lb`
别名和 Tab 补全（见 [Shell 集成](#shell-集成)）。

## 功能特性

- **网络排查与运维**：TCP 拨测与 HTTP 耗时拆解（`probe`）、纯 Go DNS/DoH 与多上游对比（`dns`）、轻量 HTTP 压测（`httpbench`）、本机监听端口查看（`ports`）、SSL 证书批量巡检与 TLS 扫描（`ssl`）、IPv4/IPv6 子网与 CIDR 冲突检测（`ipcalc`）、离线 IP 归属地（`ipgeo`）、临时 HTTP/HTTPS 服务与 Webhook 抓包（`webserver`）、Cron 解释与冲突检查（`cron`）
- **日志、配置与文本**：JSON/logfmt 日志实时着色与统计（`logview`）、JSON/YAML/TOML/INI/`.env` 语义 Diff（`sdiff`）、模板变量渲染与脱敏 `.env` 工具（`envtmpl`）、七格式互转（`convert`）、JSON 格式化校验与路径提取（`json`）、文本变换与 DBF 读取
- **终端与跨 SSH 效率**：跨平台与 SSH OSC 52 剪贴板复制（`copy`）、终端内联图片显示（`imgcat`）、二维码生成与解码（`qrcode`/`qrdecode`）
- **编解码与安全**：URL、Base64、Unicode、Hash/HMAC（含 SM3）、JWT 验签、TOTP/HOTP、BCrypt
- **中国本土离线数据**：农历/节气/干支、身份证校验与生成、车牌归属地、中文数字与人民币大写
- **生成与日常计算**：安全密码、UUID（v1/v4/v7）、日期与时间戳、进制转换、颜色转换、BMI

全部 36 个功能子命令及 `lb*` 短别名见下方 [命令速查](#命令速查) 与 [完整命令手册](docs/commands.md)。

## 环境要求

- Go 1.26 或更高版本

## 构建

```bash
go build -ldflags "-s -w" -trimpath -o lingbox .
```

## 运行

```bash
./lingbox <command> [options]
```

## 启动器集成

lingbox 通过稳定的 JSON 契约把文本类工具暴露给启动器。首个适配器是 Alfred
（macOS + Powerpack）：

```bash
# 任意启动器可消费的工具元数据
lingbox tools --json

# 机器可读结果
lingbox ipcalc --json -- 10.0.0.0/8

# Alfred Script Filter
lingbox launcher alfred --query "ip 10.0.0.0/8"
```

从 Releases 下载 `lingbox.alfredworkflow` 双击安装，或在
[`contrib/alfred`](contrib/alfred/README.md) 中执行 `sh build.sh`。关键字为
`lb`：`lb uuid`、`lb ip 10.0.0.0/8`、`lb b64 hello`、`lb ssl example.com`。
workflow 还提供 Alfred File Actions：`.dbf`（info / 导出）、JSON/YAML/CSV/
Markdown 转换、图片预览；`ssl` 和 `ipgeo` 在后台运行并自动刷新。workflow
会搜索 PATH 以及常见的 Homebrew / go 安装目录；如果二进制在别处，请设置
`LINGBOX_BIN`。

使用同一套 launcher JSON 契约的 uTools 插件位于
[`contrib/utools`](contrib/utools/README.md)。

契约与启动器无关；uTools、Raycast 适配器可以直接复用
`lingbox tools --json`，无需改动工具实现。

## 精选工具

完整参数与全部 36 个子命令的详细用法见 [docs/commands.md](docs/commands.md)（[English](docs/commands_en.md)）。下面挑几个最有辨识度、日常高频的工具：

### 跨 SSH 剪贴板复制 (`copy` / `lbcp`)

SSH 会话下自动走标准 OSC 52（兼容 `tmux` / GNU `screen` 透传），本地自动调用 `pbcopy` / `wl-copy` / `xclip` / `clip.exe`：

```bash
cat app.yaml | lbcp
lbcp ~/.ssh/id_ed25519.pub
pwd | lbcp -t
```

### 零依赖网络排查 (`probe` / `dns` / `httpbench` / `ports`)

精简容器或跳板机里没有 `nc`、`dig`、`curl`、`hey`、`ss` 时直接开箱排查：

```bash
lbprobe https://example.com              # HTTP/HTTPS 建连耗时拆解 (DNS/TCP/TLS/TTFB)
lbprobe example.com -p 22,80,443,6379    # 多端口并发扫描
lbdns example.com --compare              # 阿里/腾讯/114/CF/Google 多上游并行对比
lbbench https://example.com -n 200 -c 20 # 轻量压测 (QPS + P95/P99 + 直方图)
lbports 8080                             # 跨平台反查 8080 端口占用进程
lbports stats 80 443 --ips               # 按 TCP 状态与来源 IP 统计端口连接数
```

### 日志高亮统计与语义配置 Diff (`logview` / `sdiff` / `envtmpl`)

```bash
kubectl logs -f deploy/api | lblog --level warn   # JSON/logfmt 日志实时着色过滤
lblog app.log --stats                             # 级别、HTTP 状态码与 Top 错误汇总
lbsdiff prod.yaml staging.yaml                    # 忽略键序/注释的语义 Diff（支持跨格式）
lbenv render config.tmpl.yaml -e .env --strict    # 增强版 envsubst（默认值 + 必填校验）
```

### 临时文件收发与 Webhook 抓包 (`webserver` / `lbws`)

默认与 `python3 -m http.server` 一致；加 `-u/--upload` 开启拖拽与 `curl -F/-T` 上传，加 `--qr` 输出 1:1 局域网二维码，加 `--echo` 秒变本地 Webhook 抓包服务，支持 `--tls` 自签名 HTTPS 与 `--auth` 认证：

```bash
lbws -u --qr
lbws --echo --echo-status 200 9000
lbws --tls --auth admin:secret 8443
```

### SSL 证书巡检与 TLS 扫描 (`ssl` / `lbssl`)

```bash
lbssl check -f domains.txt --warn-days 30   # 批量域名证书到期巡检（告警退出码 1）
lbssl match server.crt server.key           # 校验证书与私钥是否匹配
lbssl host www.baidu.com                    # 扫描 TLS 协议与加密套件评级
```

### 终端图片显示与离线 IP 归属地 (`imgcat` / `ipgeo`)

```bash
lbimg photo.jpg                  # OSC 1337 / Kitty 无损显示，支持 halfblock / ascii 降级
lbip 8.8.8.8 2400:3200::1        # 纯 Go 解析 qqwry.ipdb，IPv4/IPv6 离线查询
```

### 中文离线数据工具 (`idcard` / `date lunar` / `cnnum` / `plate`)

```bash
lbid validate 11010519491231002X
lbdate lunar 2025-01-29
lbcn 12345.67 -u
lbplate 湘A
```

## Shell 集成

`lingbox shell install` 会为 `lingbox` 添加 `lb` 别名、为全部 36 个功能子命令
添加带 `lb` 前缀的短别名（如 `lbcp`、`lbws`、`lbip`、`lbqr`），并在你登录
shell 的启动文件中加载 Tab 补全（`~/.bashrc`、`~/.zshrc` 或
`~/.config/fish/config.fish`）。`install.sh` 脚本安装会自动执行；使用
Homebrew 或单独下载二进制安装时手动执行一次即可：

```bash
# 安装 lb、全部子命令别名与 Tab 补全
lingbox shell install

# 仅安装 lb 和 Tab 补全（跳过子命令别名）
lingbox shell install --no-aliases

# 查看完整别名对照表
lingbox shell aliases
```

配置片段写在标记注释之间，因此升级后再次执行只会原地更新，不会重复追加。
可用 `--dry-run` 预览结果、`--shell bash|zsh|fish` 覆盖 shell 检测、
`--rc <file>` 指定目标文件，或用 `lingbox shell uninstall` 一并移除。

如果更愿意自己管理 shell 配置，也可以直接使用 Cobra 生成的补全脚本：

```bash
# Bash
source <(lingbox completion bash)

# Zsh（需先执行 compinit）
source <(lingbox completion zsh)

# Fish
lingbox completion fish | source

# PowerShell
lingbox completion powershell | Out-String | Invoke-Expression
```

启用后，输入 `lb con<Tab>` 即可自动补全为 `convert`。

## 跨平台支持

本工具用纯 Go 编写（无 cgo），可编译为单个无外部库依赖的静态二进制文件，
开箱即可在以下平台构建：

- Windows (x86-64)
- macOS (x86-64, ARM64)
- Linux (x86-64, ARM64)

## 发布流程

打标签并推送即可触发自动发布：

```bash
git tag v1.0.0
git push origin v1.0.0
```

GitHub Actions 会自动：
1. 构建各平台二进制（Linux x86-64/ARM64、Windows x86-64、macOS x86-64/ARM64）
2. 根据提交记录生成发布说明
3. 创建 GitHub Release 并上传所有二进制文件

## 命令速查

完整说明与更多示例见 [docs/commands.md](docs/commands.md)。运行 `lingbox shell aliases` 可随时打印全部别名。

| 命令 | 别名 | 用途 | 示例 |
|------|------|------|------|
| `base` | `lbbase` | 进制转换 | `lbbase FF -f hex` |
| `base64` | `lbb64` | Base64 编解码 | `lbb64 -e 'Hello'` |
| `bcrypt` | `lbbc` | 密码哈希 | `lbbc -g mypass` |
| `bmi` | `lbbmi` | BMI 计算 | `lbbmi 170 65` |
| `cnnum` | `lbcn` | 中文数字/大写金额 | `lbcn 123 -u` |
| `color` | `lbcol` | 颜色转换 | `lbcol '#FF0000'` |
| `convert` | `lbconv` | 格式转换（JSON/YAML/CSV/Markdown） | `lbconv -i data.json -o data.yaml` |
| `copy` | `lbcp` | 复制到剪贴板（支持跨 SSH OSC 52） | `cat file.txt \| lbcp` |
| `cron` | `lbcron` | Cron 解释与下次运行时间 | `lbcron '*/5 * * * *'` |
| `date` | `lbdate` | 日期、时间戳与农历计算 | `lbdate lunar 2025-01-29` |
| `dbf` | `lbdbf` | dBase/FoxPro 表文件读取 | `lbdbf view 客户.dbf` |
| `dns` | `lbdns` | 纯 Go DNS/DoH 查询与多上游对比 | `lbdns example.com --compare` |
| `envtmpl` | `lbenv` | 模板变量渲染、`.env` 对比与脱敏查看 | `lbenv show -g DB_` |
| `hash` | `lbhash` | 哈希/HMAC（md5/sha*/sm3/crc32） | `lbhash -a sha256 abc` |
| `httpbench` | `lbbench` | 轻量并发 HTTP/HTTPS 压测 | `lbbench https://example.com -n 100 -c 10` |
| `idcard` | `lbid` | 身份证校验与测试号生成 | `lbid validate 11010519491231002X` |
| `imgcat` | `lbimg` | 终端图片显示 | `lbimg photo.jpg` |
| `ipcalc` | `lbipc` | IPv4 子网计算 | `lbipc 192.168.0.1/24` |
| `ipgeo` | `lbip` | IPv4/IPv6 归属地查询（qqwry.ipdb） | `lbip 8.8.8.8` |
| `json` | `lbjson` | JSON 格式化与校验 | `lbjson format data.json` |
| `jwt` | `lbjwt` | JWT 解析与验签 | `lbjwt --secret s <token>` |
| `logview` | `lblog` | JSON/logfmt 日志高亮、过滤与统计 | `tail -f app.log \| lblog --level warn` |
| `otp` | `lbotp` | TOTP/HOTP 验证码 | `lbotp JBSWY3DPEHPK3PXP` |
| `password` | `lbpwd` | 随机密码生成 | `lbpwd -l 24 -c 5` |
| `plate` | `lbplate` | 车牌归属地查询 | `lbplate 湘` |
| `ports` | `lbports` | 本机监听端口查看与 TCP 状态/来源 IP 连接统计 | `lbports stats 80 -i` |
| `probe` | `lbprobe` | TCP 拨测、端口扫描与 HTTP 耗时拆解 | `lbprobe https://example.com` |
| `qrcode` | `lbqr` | 二维码生成 | `lbqr 'text' -o qr.png` |
| `qrdecode` | `lbqrd` | 二维码解码 | `lbqrd qr.png` |
| `sdiff` | `lbsdiff` | JSON/YAML/TOML/INI/`.env` 语义 Diff | `lbsdiff prod.yaml staging.yaml` |
| `ssl` | `lbssl` | SSL 证书查看与 TLS 主机扫描 | `lbssl host www.baidu.com` |
| `text` | `lbtxt` | 文本大小写/转义/统计 | `lbtxt snake 'Hello World'` |
| `unicode` | `lbuni` | Unicode 编解码 | `lbuni -e '你好'` |
| `url` | `lburl` | URL 编解码 | `lburl -e '你好'` |
| `uuid` | `lbuuid` | UUID 生成 | `lbuuid -n 5 -t v7` |
| `webserver` | `lbws` | 临时 HTTP 服务与文件上传 | `lbws -u --qr` |

完整帮助：`lingbox <command> --help` · 完整手册：[docs/commands.md](docs/commands.md)

## 开源协议

Apache License 2.0
