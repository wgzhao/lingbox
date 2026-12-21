<p align="center">
  <img src="docs/logo.png" alt="lingbox logo" width="128">
</p>

<h1 align="center">lingbox</h1>

<p align="center">玲珑盒，一款离线优先的开发者工具集。</p>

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

- **URL 编码/解码**: 对 URL 字符串进行编码和解码
- **Base64 编码/解码**: 对 Base64 字符串进行编码和解码（支持 URL-safe 模式）
- **哈希与 HMAC**: 对字符串、文件或标准输入计算 MD5、SHA-1/2、SM3、CRC32 与 HMAC 摘要（`hash`）
- **JWT 解析**: 解码 header/payload、检查时间声明，并验签 HS/RS/PS/ES 令牌（`jwt`）
- **一次性密码**: 从 base32 密钥或 `otpauth://` URI 生成 TOTP/HOTP 动态码（`otp`）
- **BCrypt 密码哈希**: 生成和验证 bcrypt 密码哈希
- **二维码生成**: 生成 PNG、JPG 或 GIF 格式的二维码图片
- **二维码解码**: 从 PNG、JPG 或 GIF 二维码图片中提取文本（`qrdecode`）
- **密码生成**: 生成可定制选项的安全随机密码
- **UUID 生成**: 批量生成 UUID（支持 v1、v4、v7）
- **格式转换**: JSON、YAML、CSV、Markdown 四格式互转（pandoc 风格 `-i`/`-o`/`-t`）
- **JSON 格式化与校验**: 重新缩进 JSON、校验 JSON 语法（`json format`、`json verify`）
- **Unicode 编解码**: 文本与 \uXXXX 转义序列互转
- **文本转换**: 命名风格转换、HTML/JSON 转义、全半角转换与文本统计（`text`）
- **中文数字**: 阿拉伯数字与中文数字互转，支持小写（一百二十三）和财务大写（壹佰贰拾叁）；`rmb` 别名默认大写（`cnnum`）
- **身份证**: 校验 15/18 位身份证号，并生成用于测试的合成号码（`idcard`）
- **颜色转换**: 在 Hex、RGB、HSL 和颜色名称之间互转
- **BMI 计算**: 根据身高体重计算身体质量指数
- **进制转换**: 在二进制、八进制、十进制和十六进制之间转换
- **日期与时间戳**: 日期加减、日期差值，以及 Unix/RFC3339/时区时间戳互转（`date add|diff|ts`）
- **农历**: 公历与农历互转、闰月、二十四节气、干支与生肖（`date lunar`）
- **Cron 表达式**: 解释定时表达式并列出后续运行时间（`cron`）
- **终端图片显示**: 在终端中直接显示图片（支持 iTerm2/Kitty/half-block/ASCII）
- **SSL 证书查看**: 解析并查看 X.509 证书详情（主题、签发者、密钥强度、有效期、扩展）
- **SSL 主机扫描**: 扫描主机支持的 TLS 协议版本与加密套件（含安全评级），并检测证书信任状态
- **车牌归属地查询**: 按省份查询中国车牌代码（`plate`）
- **IPv4 子网计算**: 计算网络、广播地址、通配掩码与主机范围，支持子网/超网划分、地址段去聚合与子网拆分（`ipcalc`）
- **临时 Web 服务器**: 以 python `http.server` 风格启动临时 HTTP 服务器，目录列表与请求日志格式一致（`webserver`）
- **DBF 文件读取**: 读取 dBase/FoxPro 表文件（`dbf info|view|export`），支持 GBK/GB18030/Big5 等编码与 .fpt/.dbt 备注文件
- **IP 归属地查询**: 基于纯真 IP 库（qqwry.ipdb 标准版）查询 IPv4/IPv6 地址的归属地与运营商（`ipgeo`），数据库首次使用自动下载并缓存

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

完整参数与全部 29 个子命令的详细用法见 [docs/commands.md](docs/commands.md)（[English](docs/commands_en.md)）。下面挑几个最有辨识度、日常高频的工具：

### 跨 SSH 剪贴板复制 (`copy` / `lbcp`)

SSH 会话下自动走标准 OSC 52（兼容 `tmux` / GNU `screen` 透传），本地自动调用 `pbcopy` / `wl-copy` / `xclip` / `clip.exe`：

```bash
cat app.yaml | lbcp
lbcp ~/.ssh/id_ed25519.pub
pwd | lbcp -t
```

### 临时文件收发服务 (`webserver` / `lbws`)

默认与 `python3 -m http.server` 一致；加 `-u/--upload` 开启浏览器拖拽、`curl -F` 表单与 `curl -T` 流式上传，加 `--qr` 在终端输出严格 1:1 的二维码并自动优先选择物理局域网 IP：

```bash
lbws -u --qr
curl -T report.tar.gz http://127.0.0.1:8000/
```

### 终端图片显示 (`imgcat` / `lbimg`)

默认使用 OSC 1337 无损显示，支持 Kitty 原生、`halfblock` 真彩色和 `ascii` 灰度字符画降级，多图自动进入交互浏览模式：

```bash
lbimg photo.jpg
lbimg photo.jpg -r halfblock -w 60
cat photo.png | lbimg
```

### 离线 IP 归属地查询 (`ipgeo` / `lbip`)

纯 Go 解析 `qqwry.ipdb`，同时支持 IPv4 与 IPv6（首次使用自动下载，优先国内镜像）：

```bash
lbip 8.8.8.8
lbip 2400:3200::1
```

### SSL 证书查看与 TLS 扫描 (`ssl` / `lbssl`)

```bash
lbssl cert server.crt
lbssl host www.baidu.com
```

### 中文离线数据工具 (`idcard` / `date lunar` / `cnnum` / `plate`)

```bash
lbid validate 11010519491231002X
lbdate lunar 2025-01-29
lbcn 12345.67 -u
lbplate 湘A
```

## Shell 集成

`lingbox shell install` 会为 `lingbox` 添加 `lb` 别名、为全部 29 个功能子命令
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
| `hash` | `lbhash` | 哈希/HMAC（md5/sha*/sm3/crc32） | `lbhash -a sha256 abc` |
| `idcard` | `lbid` | 身份证校验与测试号生成 | `lbid validate 11010519491231002X` |
| `imgcat` | `lbimg` | 终端图片显示 | `lbimg photo.jpg` |
| `ipcalc` | `lbipc` | IPv4 子网计算 | `lbipc 192.168.0.1/24` |
| `ipgeo` | `lbip` | IPv4/IPv6 归属地查询（qqwry.ipdb） | `lbip 8.8.8.8` |
| `json` | `lbjson` | JSON 格式化与校验 | `lbjson format data.json` |
| `jwt` | `lbjwt` | JWT 解析与验签 | `lbjwt --secret s <token>` |
| `otp` | `lbotp` | TOTP/HOTP 验证码 | `lbotp JBSWY3DPEHPK3PXP` |
| `password` | `lbpwd` | 随机密码生成 | `lbpwd -l 24 -c 5` |
| `plate` | `lbplate` | 车牌归属地查询 | `lbplate 湘` |
| `qrcode` | `lbqr` | 二维码生成 | `lbqr 'text' -o qr.png` |
| `qrdecode` | `lbqrd` | 二维码解码 | `lbqrd qr.png` |
| `ssl` | `lbssl` | SSL 证书查看与 TLS 主机扫描 | `lbssl host www.baidu.com` |
| `text` | `lbtxt` | 文本大小写/转义/统计 | `lbtxt snake 'Hello World'` |
| `unicode` | `lbuni` | Unicode 编解码 | `lbuni -e '你好'` |
| `url` | `lburl` | URL 编解码 | `lburl -e '你好'` |
| `uuid` | `lbuuid` | UUID 生成 | `lbuuid -n 5 -t v7` |
| `webserver` | `lbws` | 临时 HTTP 服务与文件上传 | `lbws -u --qr` |

完整帮助：`lingbox <command> --help` · 完整手册：[docs/commands.md](docs/commands.md)

## 开源协议

Apache License 2.0
