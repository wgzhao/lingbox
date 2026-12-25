# lingbox 完整命令手册

[← 返回 README](../README.md) · [English](commands_en.md)

这里收录了 `lingbox` 全部子命令的详细参数与使用示例。快速查看别名对照表请运行 `lingbox shell aliases`。

## 目录

- **基础**：[查看帮助](#查看帮助)
- **编码与安全**：[URL 编码/解码](#url-编码解码) · [Base64 编码/解码](#base64-编码解码) · [哈希计算 (hash)](#哈希计算-hash) · [JWT 解析 (jwt)](#jwt-解析-jwt) · [一次性密码 (otp)](#一次性密码-otp) · [BCrypt 密码哈希](#bcrypt-密码哈希) · [Unicode 编解码](#unicode-编解码)
- **生成与计算**：[密码生成](#密码生成) · [UUID 生成](#uuid-生成) · [二维码生成](#二维码生成) · [二维码解码 (qrdecode)](#二维码解码-qrdecode) · [颜色转换](#颜色转换) · [BMI 计算](#bmi-计算) · [进制转换](#进制转换)
- **格式、日志与配置**：[格式转换 (convert)](#格式转换-convert) · [JSON 工具 (json)](#json-工具-json) · [文本转换 (text)](#文本转换-text) · [DBF 文件读取 (dbf)](#dbf-文件读取-dbf) · [结构化日志查看与统计 (logview)](#结构化日志查看与统计-logview--logfmt--log) · [结构化配置语义对比 (sdiff)](#结构化配置语义对比-sdiff) · [环境变量模板与 .env 工具 (envtmpl)](#环境变量模板与-env-工具-envtmpl--dotenv--envsubst)
- **时间与调度**：[日期计算](#日期计算) · [农历 (date lunar)](#农历-date-lunar) · [Cron 表达式 (cron)](#cron-表达式-cron)
- **终端与本土工具**：[终端图片显示 (imgcat)](#终端图片显示-imgcat) · [剪贴板复制 (copy / clip)](#剪贴板复制-copy--clip) · [中文数字 (cnnum)](#中文数字-cnnum) · [身份证 (idcard)](#身份证-idcard) · [车牌归属地查询 (plate)](#车牌归属地查询-plate)
- **网络与运维**：[SSL 工具 (ssl)](#ssl-工具-ssl) · [IPv4/IPv6 子网与 CIDR (ipcalc)](#ipv4ipv6-子网计算与-cidr-工具-ipcalc) · [临时 Web 服务器 (webserver)](#临时-web-服务器-webserver) · [IP 归属地查询 (ipgeo)](#ip-归属地查询-ipgeo) · [网络连通性探测 (probe)](#网络连通性探测-probe--tcping) · [DNS 查询与多上游对比 (dns)](#dns-查询与多上游对比-dns--dig) · [轻量 HTTP 压测 (httpbench)](#轻量-http-压测-httpbench--bench) · [本机监听端口与连接统计 (ports)](#本机监听端口与连接统计-ports)

## 查看帮助

```bash
./lingbox --help
```

## URL 编码/解码

```bash
# 编码 URL 字符串
./lingbox url -e 'hello world'
# 输出: hello+world

# 解码 URL 字符串
./lingbox url -d 'hello+world'
# 输出: hello world
```

## Base64 编码/解码

```bash
# 编码为 Base64
./lingbox base64 -e 'Hello World'
# 输出: SGVsbG8gV29ybGQ=

# 解码 Base64 字符串
./lingbox base64 -d 'SGVsbG8gV29ybGQ='
# 输出: Hello World

# URL-safe 模式（-u 需放在 -e 之前）
./lingbox base64 -u -e 'test+/string'
```

## 哈希计算 (hash)

```bash
# 默认使用 SHA-256
./lingbox hash abc
# 输出: sha256  ba7816bf8f01cfea414140de5dae2223...

# 一次计算多个算法
./lingbox hash -a md5,sm3 abc

# 计算文件哈希（流式读取，不占内存）
./lingbox hash -f archive.zip -a sha256

# HMAC（必须提供密钥）
./lingbox hash -a hmac-sha256 -k secret 'message'

# 从标准输入读取
echo -n abc | ./lingbox hash -a sha1
```

## JWT 解析 (jwt)

```bash
# 仅解码 header 和 payload，不验签
./lingbox jwt 'eyJhbGciOiJIUzI1NiIs...'

# 验证 HS256 令牌
./lingbox jwt --secret mysecret 'eyJhbGciOiJIUzI1NiIs...'

# 使用 PEM 公钥、证书或私钥验证 RS*/PS*/ES* 令牌
./lingbox jwt --public-key public.pem 'eyJhbGciOiJSUzI1NiIs...'

# 从标准输入读取令牌
cat token.txt | ./lingbox jwt --secret mysecret
```

## 一次性密码 (otp)

```bash
# 当前 TOTP 动态码（6 位，30 秒周期）
./lingbox otp JBSWY3DPEHPK3PXP

# 8 位动态码，60 秒周期
./lingbox otp -d 8 --period 60 JBSWY3DPEHPK3PXP

# 指定时间生成（Unix 秒）
./lingbox otp --at 59 -d 8 GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ
# 输出: 94287082

# HOTP
./lingbox otp --counter 5 JBSWY3DPEHPK3PXP

# otpauth:// URI（例如从认证器二维码解析得到）
./lingbox otp 'otpauth://totp/ACME:alice?secret=JBSWY3DPEHPK3PXP&issuer=ACME'
```

## BCrypt 密码哈希

```bash
# 生成 bcrypt 哈希
./lingbox bcrypt -g mypassword
# 输出: $2a$12$...

# 验证密码与哈希是否匹配
./lingbox bcrypt -v mypassword '$2a$12$...'
```

## 二维码生成

```bash
# 生成二维码（默认: qrcode.png, 300x300）
./lingbox qrcode 'https://example.com'

# 自定义输出文件和尺寸
./lingbox qrcode 'Hello World' -o mycode.png -s 500

# 不同图片格式
./lingbox qrcode 'Test' -o mycode.jpg -f JPG
```

## 二维码解码 (qrdecode)

```bash
# 解码二维码图片
./lingbox qrdecode qrcode.png

# 从标准输入读取图片
cat qrcode.png | ./lingbox qrdecode
```

## 密码生成

```bash
# 生成 16 位密码（默认）
./lingbox password

# 生成 24 位密码
./lingbox password -l 24

# 生成多个密码
./lingbox password -c 5

# 纯数字密码
./lingbox password -d

# 纯大写字母密码
./lingbox password -u

# 不含特殊字符的密码
./lingbox password -n
```

## UUID 生成

```bash
# 生成一个 v4 UUID（默认）
./lingbox uuid

# 生成 5 个 UUID
./lingbox uuid -n 5

# 生成 UUID v7（时间有序、可排序）
./lingbox uuid -t v7

# 生成 UUID v1（基于时间）
./lingbox uuid -t v1
```

## 格式转换 (convert)

在 JSON、YAML、TOML、INI、`.env`、CSV、Markdown 七种格式间互转，采用
pandoc 风格的 `-i`/`-o`/`-f`/`-t` 参数。输入格式由 `-f` 或 `-i` 文件后缀
决定（stdin 且未指定 `-f` 时自动检测）；目标格式由 `-t` 指定，省略时按
`-o` 文件后缀猜测。

输入格式：`json`、`yaml`/`yml`、`toml`、`ini`、`env`、`csv`。输出格式：
`json`、`yaml`、`toml`、`ini`、`env`、`csv`、`markdown`。

CSV 输出要求顶层为对象数组（首行表头）或标量数组；Markdown 输出还支持
标量数组（无序列表）和顶层对象（键值两列表格）。单元格中的嵌套对象/数组
会编码为紧凑 JSON 字符串。CSV 输入以首行为表头，单元格保持字符串（不推断
类型）。`.env` 支持 `.env` 与 `.env.*` 文件名自动识别，输出时嵌套对象会
自动按 `_` 扁平化为大写/原键名。

```bash
# JSON 转 YAML（目标格式按 -o 后缀猜测）
./lingbox convert -i data.json -o data.yaml

# TOML / INI / .env 互转
./lingbox convert -i config.toml -t json
./lingbox convert -i .env -t yaml
./lingbox convert -i app.ini -o app.toml

# CSV 转 Markdown
./lingbox convert -i data.csv -t markdown

# JSON 转 CSV
./lingbox convert -i data.json -o data.csv

# 从标准输入读取（自动检测格式，或用 -f 显式指定）
cat data.json | ./lingbox convert -t yaml
cat .env | ./lingbox convert -f env -t json
curl -s https://api.example.com/data | ./lingbox convert -o out.yaml

# 输出 Markdown 表格
./lingbox convert -i data.yaml -o table.md
```

## JSON 工具 (json)

```bash
# 格式化（重新缩进）JSON，保持 key 原始顺序
./lingbox json format data.json
cat data.json | ./lingbox json format --indent 4

# 按键排序和/或压缩为单行
cat data.json | ./lingbox json format --sort-keys --compact

# 校验 JSON 语法（失败时退出码为 1，并报告行列位置）
./lingbox json verify data.json
cat data.json | ./lingbox json verify -q   # 成功时静默

# 轻量路径提取（类 jq 语法，无 jq 环境下救急；路径不存在时退出码为 1）
cat pod.json | ./lingbox json get .metadata.name -r
./lingbox json get '.items[].metadata.name' pods.json -c
./lingbox json get '.items[-1].id' data.json -r
./lingbox json get '.metadata.labels["app.kubernetes.io/name"]' pod.json -r
```

## Unicode 编解码

```bash
# 中文转 \uXXXX
./lingbox unicode -e '你好世界'
# 输出: 你好世界

# \uXXXX 转回中文
./lingbox unicode -d '你好世界'
# 输出: 你好世界

# 自动识别模式（纯文本→编码，含\u→解码）
./lingbox unicode '你好'
```

## 文本转换 (text)

```bash
# 命名风格转换
./lingbox text snake "Hello World"     # hello_world
./lingbox text camel hello_world       # helloWorld
./lingbox text kebab "XMLHttpRequest"  # xml-http-request
./lingbox text slug "Hello, World!"    # hello-world

# 转义
./lingbox text html-encode '<a href="x">'
./lingbox text json-unescape 'hello\nworld'
./lingbox text fullwidth ABC123        # ＡＢＣ１２３

# 统计：字符、字节、单词、行数、CJK、阅读时间
./lingbox text stats "Hello 世界"

# 从标准输入读取
echo 'Hello World' | ./lingbox text snake
```

## 中文数字 (cnnum)

```bash
# 小写中文数字（默认）
./lingbox cnnum 123               # 一百二十三
./lingbox cnnum 100000001         # 一亿零一

# 财务大写
./lingbox cnnum --style upper 123 # 壹佰贰拾叁
./lingbox rmb 123                 # 壹佰贰拾叁（rmb 别名默认大写）

# 自动识别反向转换
./lingbox cnnum 壹佰贰拾叁        # 123
./lingbox cnnum 一万亿            # 1000000000000

# 小数与负数
./lingbox cnnum -12.30            # 负十二点三零
./lingbox cnnum 零点零五          # 0.05

# 从标准输入读取
echo 123 | ./lingbox cnnum
```

## 身份证 (idcard)

```bash
# 校验 18 位和 15 位身份证号
./lingbox idcard validate 11010519491231002X
./lingbox idcard validate 110105491231002

# 严格模式：未知或历史区划码视为无效
./lingbox idcard validate --strict 11010519491231002X

# 生成测试用身份证号
./lingbox idcard generate
./lingbox idcard generate --region 310104 --birth 1985-06-15 --gender female -n 5
./lingbox idcard generate --json
```

校验内容包括格式、出生日期、性别、校验位和行政区划名称。区划数据内嵌
（当前县级代码，来源于
[modood/Administrative-divisions-of-China](https://github.com/modood/Administrative-divisions-of-China)，
WTFPL），使用历史区划码的老身份证会给出警告；`--strict` 可将其视为无效。

生成的号码仅供表单测试使用，可能与真实号码重合，不可作为真实身份使用。

## 颜色转换

```bash
# 颜色名称
./lingbox color 'red'

# Hex 格式
./lingbox color '#FF0000'

# RGB 格式
./lingbox color 'rgb(255, 0, 0)'

# HSL 格式
./lingbox color 'hsl(0, 100%, 50%)'

# 多词颜色名称
./lingbox color 'dark gray'
./lingbox color 'light yellow'
```

## BMI 计算

```bash
# 计算 BMI（身高 cm，体重 kg）
./lingbox bmi 170 65
# 输出:
#   Height: 170.0 cm
#   Weight: 65.0 kg
#   BMI: 22.5 (Normal weight)
```

## 进制转换

```bash
# 十进制转其他进制
./lingbox base 255

# Hex 转其他进制
./lingbox base FF --from hex

# 带前缀自动识别
./lingbox base "0xFF"

# 二进制转其他进制
./lingbox base 1010 -f bin
```

## 日期计算

```bash
# 日期加减天数（负数用 -- 分隔）
./lingbox date add 2026-01-01 10
./lingbox date add 2026-01-01 -- -30

# 计算两个日期差值
./lingbox date diff 2026-01-01 2026-07-26

# 计算精确到时间的差值
./lingbox date diff "2026-01-01 12:00:00" "2026-01-02 14:30:00"

# Unix 秒或毫秒（自动识别），可指定时区
./lingbox date ts 1735689600
./lingbox date ts 1735689600000 --tz UTC

# RFC3339 或本地日期字符串
./lingbox date ts --tz Asia/Shanghai '2025-01-01 08:00:00'

# 当前时间
./lingbox date ts
```

## 农历 (date lunar)

```bash
# 公历转农历（默认今天）
./lingbox date lunar 2025-01-29
# 农历: 2025年正月初一 / 乙巳年 / 蛇

# 农历转公历；--leap 表示闰月
./lingbox date lunar --lunar 2025-01-01
./lingbox date lunar --lunar 2025-06-01 --leap

# 查询某年的二十四节气
./lingbox date lunar --terms --year 2025

# 机器可读的完整信息
./lingbox date lunar --json 2025-01-29
```

支持年份范围：1900–2100。

## Cron 表达式 (cron)

支持标准 5 字段、含秒的 6 字段、含年份的 7 字段 Quartz 表达式以及常用
`@` 宏；日期与星期字段支持 Quartz 扩展修饰符（`L`、`L-n`、`nW`、`dowL`、
`dow#n`）。

```bash
# 解释表达式并列出后续 5 次运行时间
./lingbox cron '*/5 * * * *'
./lingbox cron '0 9 * * MON-FRI' -n 10

# 六字段表达式包含秒字段，七字段表达式包含年份
./lingbox cron '30 * * * * *'
./lingbox cron '0 0 12 * * ? 2027'

# Quartz 扩展修饰符（月末、最近工作日、每月最后/第 N 个周几）
./lingbox cron '0 0 L * *' -n 3
./lingbox cron '0 9 15W * ?' -n 3
./lingbox cron '0 10 ? * MON#3' -n 3

# 支持宏
./lingbox cron '@daily'

# 固定起点，便于核对调度
./lingbox cron '0 0 1 * *' --from 2026-01-01T00:00:00Z --tz UTC -n 3

# 检测多条 Cron 的触发时间冲突（便于定时任务错峰）
./lingbox cron overlap '*/15 * * * *' '*/20 * * * *' --window 24h
./lingbox cron overlap '0 * * * *' '1 * * * *' --within 2m --window 12h
./lingbox cron overlap '0 2 * * *' '0 2 * * 0' --window 14d --json
```

## 终端图片显示 (imgcat)

在终端中直接显示图片。默认使用 OSC 1337（iTerm2 协议），支持 iTerm2、WezTerm、
Warp、kaku、kitty（兼容模式）、VS Code 终端等，输出无损画质。

```bash
# 显示图片（自动选择最佳渲染方式）
./lingbox imgcat photo.jpg

# 指定输出宽度（字符列数）
./lingbox imgcat photo.png -w 60

# 手动指定渲染器
./lingbox imgcat photo.jpg -r halfblock   # ANSI ▀ 字符（通用兼容）
./lingbox imgcat photo.jpg -r iterm2      # OSC 1337 无损（默认）
./lingbox imgcat photo.jpg -r kitty       # Kitty 原生协议
./lingbox imgcat photo.jpg -r ascii       # 灰度字符画

# 从标准输入读取
cat photo.png | ./lingbox imgcat

# 交互式浏览多张图片（方向键/空格翻页，q 退出）
./lingbox imgcat photo1.jpg photo2.jpg photo3.png

# 自动展开通配符（适用于引号包裹的参数）
./lingbox imgcat "875*.png"
./lingbox imgcat photo1.jpg "screenshot-*.png"

```

## 剪贴板复制 (copy / clip)

将文件或标准输入复制到系统剪贴板，支持**跨 SSH** 使用（原理同 iTerm2 的 `it2copy`）。

- **SSH 会话下**：自动发送标准 OSC 52 转义序列，由本地终端写入本机剪贴板（支持 iTerm2、WezTerm、Kitty、Ghostty、Warp、Alacritty、VS Code 终端，自动适配 `tmux` / GNU `screen` 透传）。
- **本地会话下**：优先调用系统原生剪贴板工具（`pbcopy`、`wl-copy`、`xclip`、`xsel`、`clip.exe`），无桌面环境时自动回退到 OSC 52。

```bash
# 从管道复制到剪贴板
cat app.yaml | ./lingbox copy

# 复制文件内容（支持多个文件，支持别名 clip）
./lingbox copy ~/.ssh/id_ed25519.pub
./lingbox clip part1.txt part2.txt

# 去除末尾换行符（适合复制路径、Token 等单行输出）
pwd | ./lingbox copy -t

# 强制使用 OSC 52 或本地剪贴板
./lingbox copy -m osc52 report.txt
./lingbox copy -m native report.txt

# 显示复制字节数与所用后端
cat token.txt | ./lingbox copy -v
```

> 提示：在 iTerm2 中需勾选 `Settings > General > Selection > Applications in terminal may access clipboard`；在 `tmux` 中需开启 `set -g allow-passthrough on`。

## SSL 工具 (ssl)

### 证书查看 (ssl cert)

解析并展示 X.509 证书的详细信息：主题与签发者、签名算法、公钥及密钥
强度、有效期（含是否过期）、扩展信息（SAN、密钥用途、SKI/AKI、OCSP、
CRL、证书策略等）。

```bash
# 从文件读取（支持 PEM 或 DER 格式的 .crt 文件）
./lingbox ssl cert server.crt
./lingbox ssl cert -f fullchain.pem

# 直接输入 PEM 内容（单行、带 \n 转义也可）
./lingbox ssl cert '-----BEGIN CERTIFICATE-----...'

# 从标准输入读取
cat cert.pem | ./lingbox ssl cert
```

### 主机扫描 (ssl host)

连接目标主机，报告其支持的 TLS 协议版本、各版本接受的加密套件（INSECURE
红色 / WEAK 黄色标注）、以及所出示证书的有效期、信任状态和主机名匹配情况。

```bash
# 默认使用 443 端口
./lingbox ssl host www.baidu.com

# 指定端口
./lingbox ssl host https://www.baidu.com:8443
./lingbox ssl host example.com:8443

# 自定义握手超时（默认 5 秒）
./lingbox ssl host www.baidu.com -t 10

# 静默模式：不显示进度（用于批处理/脚本）
./lingbox ssl host www.baidu.com -q
```

扫描进度默认在终端上显示，输出到 stderr（重定向 stdout 不会污染报告）；
stderr 不是终端时自动关闭进度。

说明：Go 的 TLS 客户端不支持 SSL 3.0，无法探测该协议；TLS 1.3 的加密
套件不可逐套件协商，按组列出。

### 批量证书到期巡检 (ssl check)

并发连接多个主机，按紧急程度排序输出证书剩余天数、到期日与信任状态。
任意主机出现连接错误、已过期或剩余天数不超过 `--warn-days`（默认 30 天）
时返回退出码 `1`，可直接接入 CI 或定时巡检脚本。

```bash
# 检查多个域名
./lingbox ssl check example.com github.com:443

# 从文件读取主机列表（每行一个，支持 # 注释；-f - 表示从 stdin 读取）
./lingbox ssl check -f domains.txt --warn-days 15 -c 20
cat domains.txt | ./lingbox ssl check -f - --json
```

### 证书与私钥匹配校验 (ssl match)

比对证书（PEM/DER）与私钥（PEM/DER：PKCS#8、PKCS#1 RSA、SEC1 EC、Ed25519）
的公钥是否一致，并输出双方的算法与 SPKI SHA-256 指纹；不匹配时退出码为 `1`。

```bash
./lingbox ssl match server.crt server.key
./lingbox ssl match fullchain.pem privkey.pem --json
```

### 证书格式转换 (ssl convert)

在 PEM 与 DER 格式间互转，目标格式可由 `-t` 指定或根据 `-o` 扩展名推断。

```bash
./lingbox ssl convert cert.pem -o cert.der
./lingbox ssl convert cert.der -t pem
cat cert.der | ./lingbox ssl convert -t pem -o cert.pem
```

## 车牌归属地查询 (plate)

按省份或直辖市查询车牌代码。参数支持简称（湘）、全称（湖南省）或不带
行政后缀的名称（湖南）。

```bash
# 查询单个省份
./lingbox plate 湘
./lingbox plate 湖南省
./lingbox plate 湖南

# 分页列出全国 31 个省级行政区（Enter 下一页，q 退出）
./lingbox plate

# 调整每页省份数量（交互模式）
./lingbox plate -n 10

# 非交互：管道或重定向输出时一次性全部打印
./lingbox plate | grep 湘
```

## IPv4/IPv6 子网计算与 CIDR 工具 (ipcalc)

IPv4 部分移植自 [Krischan Jodies 的 ipcalc](http://jodies.de/ipcalc)（v0.41），
计算网络地址、广播地址、Cisco 通配掩码与主机范围并以二进制展示；同时支持
IPv6 CIDR 计算、CIDR 包含/重叠检测与等长子网拆分（均支持 `--json`）。

```bash
# 基本计算（省略掩码时 IPv4 默认 /24，IPv6 默认 /64）
./lingbox ipcalc 192.168.0.1/24
./lingbox ipcalc 2001:db8::1/64

# 支持点分十进制与通配（反）掩码
./lingbox ipcalc 192.168.0.1/255.255.128.0
./lingbox ipcalc 192.168.0.1 0.0.63.255

# 子网划分（第二个掩码大于第一个）与超网合并（第二个掩码小于第一个）
./lingbox ipcalc 192.168.0.1 255.255.255.0 255.255.255.128
./lingbox ipcalc 10.0.0.1 255.255.255.0 255.255.0.0

# 地址段去聚合为 CIDR 块
./lingbox ipcalc 192.168.1.10 - 192.168.2.5
./lingbox ipcalc 192.168.1.10 192.168.2.5 -r

# 按主机数拆分网络为子网
./lingbox ipcalc 10.0.0.0/24 -s 100 50 25

# 按目标前缀长度均分子网（支持 IPv4/IPv6，--limit 默认 256）
./lingbox ipcalc 10.0.0.0/24 --prefix 26
./lingbox ipcalc 2001:db8::/48 --prefix 52 --limit 16

# 检查 IP 或子网是否包含于父 CIDR（不包含时退出码为 1）
./lingbox ipcalc --contains 10.0.0.0/8 10.1.2.3
./lingbox ipcalc --contains 2001:db8::/32 2001:db8:1::/48

# 检查多组 CIDR 是否重叠（存在重叠时退出码为 1）
./lingbox ipcalc --overlap 10.0.0.0/16 10.0.1.0/24 192.168.0.0/16

# 只打印地址所属类别的自然掩码
./lingbox ipcalc -c 192.168.0.1   # -> 24

# 关闭二进制显示 / 关闭颜色
./lingbox ipcalc 192.168.0.1/24 -b
./lingbox ipcalc 192.168.0.1/24 -n
```

颜色在终端下自动开启（遵循 `NO_COLOR`），可用 `-n` 关闭。原脚本残留的
两行调试输出（"WILDCARD" 与 "INVALID NETMASK"）有意未移植。

## 临时 Web 服务器 (webserver)

以与 `python3 -m http.server` 相同的界面在当前目录启动临时 HTTP/HTTPS
服务器：启动信息、请求日志格式、目录列表与错误页面均一致，并额外提供
文件上传、Webhook 抓包回显、自签名 HTTPS 与 Basic Auth 认证。

```bash
# 在 8000 端口服务当前目录（默认）
./lingbox webserver

# 指定目录和端口
./lingbox webserver 8080
./lingbox webserver -d ~/public

# 只绑定本机回环地址
./lingbox webserver -b 127.0.0.1

# 端口 0 自动选取空闲端口（启动信息中显示）
./lingbox webserver 0

# 开启文件上传（支持浏览器拖拽、curl -F 表单与 curl -T 直传）并打印局域网二维码
./lingbox webserver -u --qr

# 开启上传且允许覆盖同名文件
./lingbox webserver -u --overwrite -d /tmp/inbox 8080

# 启用临时自签名 HTTPS 与 HTTP Basic Auth 认证
./lingbox webserver --tls --auth admin:secret --qr 8443

# Webhook / 请求抓包回显模式（终端打印完整请求头与 Body，返回 JSON 回显）
./lingbox webserver --echo 9000
./lingbox webserver --echo --echo-status 502 --echo-delay 500ms 9000

# 通过 curl 上传文件
curl -F "file=@report.tar.gz" http://127.0.0.1:8000/
curl -T report.tar.gz http://127.0.0.1:8000/
```

自动识别 MIME 类型、支持 index.html、URL 解码与目录列表。路径穿越
（".."）会被拦截。开启 `-u/--upload` 后，采用流式临时文件原子落盘，默认
同名文件自动重命名避让（`foo (1).txt`），目录含 `index.html` 时也可访问
`/_upload` 打开上传页。开启 `--tls` 会在内存中动态生成含 `localhost` 与
本机/局域网 IP SAN 的自签名 ECDSA 证书。开启 `--echo` 后接受任意方法与
路径，自动格式化 JSON 请求体，便于调试 Webhook 回调与模拟故障响应。
请求日志按 python 格式输出到 stderr；Ctrl-C 优雅退出（输出
"Keyboard interrupt received, exiting."）。

## DBF 文件读取 (dbf)

读取 dBase / FoxPro 数据库表文件（.dbf），支持常见字段类型
（C/N/F/D/L/M/I/T/Y/B）与备注文件（.fpt/.dbt）。

```bash
# 查看文件头、编码与字段信息
./lingbox dbf info 客户.dbf

# 以对齐表格浏览记录（中文按双列宽对齐）
./lingbox dbf view 客户.dbf -n 10

# 默认隐藏已删除记录；--include-deleted 显示（以 * 标记）
./lingbox dbf view 客户.dbf --include-deleted

# 强制指定编码（默认按语言驱动 ID 自动识别，缺失时回退 GBK）
./lingbox dbf view 客户.dbf -e gbk

# 导出为 CSV 或带类型的 JSON
./lingbox dbf export 客户.dbf -o 客户.csv
./lingbox dbf export 客户.dbf --json
```

文本编码按文件语言驱动 ID 自动识别（0x4D/0x7A = GBK），未设置时默认
GBK。带加密标记的表拒绝读取。Microsoft Access（.mdb/.accdb）是另一种
格式，不支持。

## IP 归属地查询 (ipgeo)

使用纯真 IP 库 IPIP.net 格式标准版（qqwry.ipdb）查询 IPv4 和 IPv6 地址的
归属地与运营商，数据来源于
[metowolf/qqwry.ipdb](https://github.com/metowolf/qqwry.ipdb)（每周更新）。

约 41 MB 的数据库文件在首次使用时自动下载到用户缓存目录（优先国内镜像，
失败后依次回退至官方 CDN），之后离线即可使用：

| 平台 | 数据库默认路径 |
|------|----------------|
| macOS | `~/Library/Caches/ling-box/qqwry.ipdb` |
| Linux | `~/.cache/ling-box/qqwry.ipdb`（或 `$XDG_CACHE_HOME/ling-box`） |
| Windows | `%LocalAppData%\ling-box\qqwry.ipdb` |

支持任意标准 IPIP.net `.ipdb` 数据库文件，可通过 `--db` 手动指定。

```bash
# 单个查询（首次使用自动下载数据库）
./lingbox ipgeo 8.8.8.8

# 一次查询多个地址（支持 IPv4 与 IPv6）
./lingbox ipgeo 114.114.114.114 2400:3200::1

# 结构化 JSON 输出（含国家、省、市、区县、运营商、国家代码等）
./lingbox ipgeo --json 8.8.8.8

# 强制更新数据库
./lingbox ipgeo --update 8.8.8.8

# 指定自定义 .ipdb 数据库文件
./lingbox ipgeo --db /path/to/qqwry.ipdb 8.8.8.8
```

## 网络连通性探测 (probe / tcping)

无需 `nc`/`telnet`/`curl`，集 TCP 端口拨测、多端口扫描与 HTTP/HTTPS
链路耗时拆解（类 `httpstat`）于一体，支持 `--json`。

```bash
# TCP 端口拨测（默认 4 次，输出 min/avg/p95/max 延迟与丢包率）
./lingbox probe example.com:443 -c 5 -i 500ms

# 多端口批量扫描（支持逗号列表与连续区间）
./lingbox probe example.com -p 22,80,443,3306,6379,8000-8005

# HTTP/HTTPS 建连耗时拆解（DNS / TCP / TLS / TTFB / Transfer / Total）
./lingbox probe https://example.com
./lingbox probe https://api.example.com/health -H "Authorization: Bearer tok" -k --json
```

## DNS 查询与多上游对比 (dns / dig)

纯 Go RFC 1035 DNS 客户端（无需安装 `dig`/`nslookup`），支持 UDP/TCP 与
DNS-over-HTTPS（DoH），覆盖 A/AAAA/CNAME/MX/TXT/NS/SOA/PTR/SRV/CAA
记录，并支持多公共 DNS 并行比对以快速发现解析传播延迟或劫持差异。

```bash
# 基本查询（支持 dig 风格的 @server 与记录类型位置参数）
./lingbox dns example.com
./lingbox dns example.com AAAA
./lingbox dns @8.8.8.8 example.com MX

# 反向解析（自动转换 IPv4/IPv6 为 in-addr.arpa / ip6.arpa）
./lingbox dns -t PTR 8.8.8.8

# 通过 DoH 查询（内置预设：ali / cloudflare / google / quad9，或自定义 https:// URL）
./lingbox dns example.com --doh cloudflare

# 多公共 DNS 并行对比（阿里 / 腾讯 DNSPod / 114 / Cloudflare / Google）
./lingbox dns example.com --compare
./lingbox dns example.com AAAA --compare --json
```

## 轻量 HTTP 压测 (httpbench / bench)

纯 Go 并发 HTTP/HTTPS 压测工具，输出 QPS、状态码分布、P50/P90/P95/P99
延迟与 ASCII 延迟直方图，支持按请求总数（`-n`）或持续时间（`-z`）压测。

```bash
# 20 并发发送 200 次请求
./lingbox httpbench https://example.com -n 200 -c 20

# 按持续时间压测 10 秒
./lingbox httpbench http://127.0.0.1:8080/health -z 10s -c 16

# POST JSON 并跳过证书校验，输出 JSON 报告
./lingbox httpbench https://api.example.com/v1/echo -X POST \
  -H "Content-Type: application/json" -d '{"ok":true}' -k -n 50 --json
```

## 本机监听端口与连接统计 (ports)

跨平台统一查看本机正在监听的 TCP/UDP 端口、绑定地址、PID 与进程名，并支持通过
`ports stats`（别名 `stat` / `st`）按连接状态（`ESTABLISHED`、`TIME_WAIT`、
`CLOSE_WAIT`、`LISTEN` 等）及来源远端 IP 统计一个或多个本地端口的 TCP 连接情况。
Linux 下直接读取 `/proc/net/*`（容器内无需 `ss`/`netstat`/`lsof`），
macOS 使用系统自带 `lsof`/`netstat`，Windows 使用 `netstat`/`tasklist`。

```bash
# 列出全部监听端口
./lingbox ports

# 反查指定端口被哪个进程占用
./lingbox ports 8080

# 按进程名过滤或仅看 TCP/UDP
./lingbox ports -p nginx
./lingbox ports --tcp --json

# 按连接状态统计单个或多个端口的 TCP 连接数（默认仅显示状态统计）
./lingbox ports stats 80
./lingbox ports stats 80 443 8080
./lingbox ports stats 80,443

# 不指定端口时统计本机全部 TCP 连接状态分布
./lingbox ports stats

# 附带显示连接该端口的远端 IP 列表并按 IP 计数（默认展示 Top 20，--top 0 显示全部）
./lingbox ports stats 80 --ips
./lingbox ports stats 80 -i --top 0

# 按状态过滤（支持 EST/TW/CW 等简写），快速定位 TIME_WAIT / CLOSE_WAIT 来源 IP
./lingbox ports stats 80 -i -s TIME_WAIT
./lingbox ports stats 80 -i -s est,tw

# 输出机器可读 JSON
./lingbox ports stats 80 443 -i --json
```

## 结构化日志查看与统计 (logview / logfmt / log)

从 stdin 管道或文件读取 JSON / logfmt 日志，自动按级别着色、格式化时间戳、
支持按最低日志级别（`--level`）、字段键值（`-f key=val` / `-f key!=val`）
与关键字（`-g`）过滤，并可用 `--stats` 汇总级别计数、HTTP 状态码分布与
Top 错误消息。

```bash
# 管道实时高亮查看 JSON / logfmt 日志
kubectl logs -f deploy/api | ./lingbox logview
tail -f app.log | ./lingbox logview --level warn

# 按字段过滤（支持 = 与 !=）
./lingbox logview app.log -f service=orders -f env!=dev

# 统计日志级别、HTTP 状态码分布与高频错误
./lingbox logview app.log --stats
./lingbox logview app.log --stats --json
```

## 结构化配置语义对比 (sdiff)

对 JSON、YAML、TOML、INI、`.env` 做语义 Diff，自动忽略键顺序、注释与空白
格式差异，并支持跨格式比对（如 JSON vs YAML）。一致时退出码为 `0`，有差异
时退出码为 `1`。

```bash
# 对比两个配置文件
./lingbox sdiff prod.yaml staging.yaml
./lingbox sdiff config.json config.yaml
./lingbox sdiff .env.example .env

# 静默模式（仅通过退出码判断）或 JSON 输出
./lingbox sdiff -q a.toml b.toml
./lingbox sdiff a.yaml b.yaml --json
```

## 环境变量模板与 .env 工具 (envtmpl / dotenv / envsubst)

提供增强版模板变量替换、`.env` 文件差异比对与自动脱敏的环境变量查看：

- `render`：支持 `$VAR`、`${VAR:-default}`、`${VAR-default}`、`${VAR:?err}`、
  `${VAR?err}` 与 `$$` 转义；支持 `-e` 加载 `.env`、`-D KEY=VAL` 覆盖与 `--strict` 严格校验。
- `diff`：对比两个 `.env` 文件的缺失键、多余键与变更值（敏感值默认脱敏，`--keys-only` 仅查键差异）。
- `show`：按字母序输出当前进程环境变量或 `.env` 文件，自动对 `SECRET`/`TOKEN`/`PASSWORD`/`KEY` 等敏感键打码。

```bash
# 渲染模板（替代缺失的 envsubst，支持默认值与必填校验）
./lingbox envtmpl render config.tmpl.yaml -e .env -o config.yaml
cat deploy.yaml.tmpl | ./lingbox envtmpl render --strict -D TAG=v1.2.0

# 对比 .env.example 与 .env（排查漏配环境变量）
./lingbox envtmpl diff .env.example .env --keys-only

# 脱敏打印环境变量（排查现场配置避免泄露密钥）
./lingbox envtmpl show
./lingbox envtmpl show -g DB_
./lingbox envtmpl show .env --unmask
```
