<p align="center">
  <img src="docs/logo.png" alt="lingbox logo" width="128">
</p>

<h1 align="center">lingbox</h1>

<p align="center">玲珑盒 — an offline-first CLI toolbox for developers.</p>

<p align="center">
  <a href="https://github.com/wgzhao/lingbox/releases/latest"><img src="https://img.shields.io/github/v/release/wgzhao/lingbox" alt="Latest Release"></a>
  <a href="https://github.com/wgzhao/lingbox/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/wgzhao/lingbox/ci.yml?label=CI" alt="CI"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/github/go-mod/go-version/wgzhao/lingbox" alt="Go Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/wgzhao/lingbox" alt="License"></a>
  <a href="https://github.com/wgzhao/lingbox/releases"><img src="https://img.shields.io/github/downloads/wgzhao/lingbox/total" alt="Downloads"></a>
</p>

<p align="center"><a href="README.md">中文文档</a> · <a href="docs/commands_en.md">Command Reference</a></p>

## Installation

### Homebrew (macOS / Linux)

```bash
brew tap wgzhao/tap
brew install lingbox
```

### Shell script (macOS / Linux)

Downloads the latest precompiled binary for your OS and architecture (no Go required):

```bash
curl -fsSL https://raw.githubusercontent.com/wgzhao/lingbox/master/install.sh | bash
```

Customize with `--install-dir <dir>` (or `LINGBOX_INSTALL_DIR`), or pin a
version with `LINGBOX_VERSION` (e.g. `LINGBOX_VERSION=0.5.0`). The binary is
SHA-256 verified against the release digest. The installer also sets up the
`lb` alias and tab completion in your shell (skip with
`LINGBOX_NO_SHELL_SETUP=1`).

### From source

Requires [Go](https://go.dev/dl/) 1.26 or higher. See [Building](#building) below.

For Homebrew or source installs, run `lingbox shell install` once to add the
`lb` alias and tab completion (see [Shell Integration](#shell-integration)).

## Features

- **Network & Ops**: TCP ping & HTTP timing breakdown (`probe`), pure-Go DNS/DoH & multi-resolver compare (`dns`), HTTP load tester (`httpbench`), cross-platform listening ports (`ports`), SSL batch expiry check & TLS scan (`ssl`), IPv4/IPv6 CIDR tools (`ipcalc`), offline IP geolocation (`ipgeo`), temp HTTP/HTTPS server with upload & webhook echo (`webserver`), Cron with Quartz & overlap checks (`cron`)
- **Logs, Configs & Text**: JSON/logfmt log colorizer & stats (`logview`), semantic diff for JSON/YAML/TOML/INI/`.env` (`sdiff`), enhanced `envsubst` & secret-masked `.env` tools (`envtmpl`), 7-format converter (`convert`), JSON format/verify/get (`json`), text transforms & DBF reader
- **Terminal & SSH Productivity**: Cross-platform & SSH OSC 52 clipboard copy (`copy`), inline terminal images (`imgcat`), QR code generation & decoding (`qrcode`/`qrdecode`)
- **Encoding & Security**: URL, Base64, Unicode, Hash/HMAC (including SM3), JWT verification, TOTP/HOTP, BCrypt
- **Chinese Offline Data**: Lunar calendar/solar terms/sexagenary cycle, ID card check & generate, license plate lookup, Chinese numerals & RMB uppercase
- **Generators & Calculators**: Secure passwords, UUIDs (v1/v4/v7), date & timestamp tools, base & color conversion, BMI

See [Quick Reference](#quick-reference) below or the [full command reference](docs/commands_en.md) for all 36 functional subcommands and `lb*` aliases.

## Requirements

- Go 1.26 or higher

## Building

```bash
go build -ldflags "-s -w" -trimpath -o lingbox .
```

## Running

```bash
./lingbox <command> [options]
```

## Launcher integrations

lingbox exposes its text tools to launchers through a stable JSON contract.
Alfred is the first adapter (macOS + Powerpack):

```bash
# Tool metadata any launcher can consume
lingbox tools --json

# Machine-readable results
lingbox ipcalc --json -- 10.0.0.0/8

# Alfred Script Filter
lingbox launcher alfred --query "ip 10.0.0.0/8"
```

Download `lingbox.alfredworkflow` from the releases page and double-click it,
or build it from [`contrib/alfred`](contrib/alfred/README.md). The keyword is
`lb`: `lb uuid`, `lb ip 10.0.0.0/8`, `lb b64 hello`, `lb ssl example.com`.
The workflow also provides Alfred File Actions for `.dbf` (info/export),
JSON/YAML/CSV/Markdown conversion and images; `ssl` and `ipgeo` run in the
background and refresh automatically. The workflow searches PATH and the
usual Homebrew/go install locations; set `LINGBOX_BIN` if your binary lives
elsewhere.

A uTools plugin using the same launcher JSON contract lives in
[`contrib/utools`](contrib/utools/README.md).

The contract is launcher-independent; uTools and Raycast adapters can reuse
`lingbox tools --json` without touching the tools.

## Highlights

Full flags and examples for all 36 subcommands live in [docs/commands_en.md](docs/commands_en.md) ([中文](docs/commands.md)). A few standout tools:

### Clipboard Copy over SSH (`copy` / `lbcp`)

Emits standard OSC 52 over SSH (with automatic `tmux` / GNU `screen` passthrough), and uses `pbcopy` / `wl-copy` / `xclip` / `clip.exe` locally:

```bash
cat app.yaml | lbcp
lbcp ~/.ssh/id_ed25519.pub
pwd | lbcp -t
```

### Zero-Dep Network Troubleshooting (`probe` / `dns` / `httpbench` / `ports`)

Diagnose connectivity inside minimal containers or jumpboxes without `nc`, `dig`, `curl`, `hey`, or `ss`:

```bash
lbprobe https://example.com              # HTTP/HTTPS timing breakdown (DNS/TCP/TLS/TTFB)
lbprobe example.com -p 22,80,443,6379    # concurrent multi-port scan
lbdns example.com --compare              # compare AliDNS/DNSPod/114/Cloudflare/Google
lbbench https://example.com -n 200 -c 20 # lightweight load test (QPS + P95/P99 + histogram)
lbports 8080                             # cross-platform lookup for port 8080 owner
lbports stats 80 443 --ips               # TCP state & remote IP connection stats by port
```

### Structured Log Viewer & Semantic Config Diff (`logview` / `sdiff` / `envtmpl`)

```bash
kubectl logs -f deploy/api | lblog --level warn   # live JSON/logfmt colorized filtering
lblog app.log --stats                             # level, HTTP status & top error summary
lbsdiff prod.yaml staging.yaml                    # semantic diff (ignores key order & comments)
lbenv render config.tmpl.yaml -e .env --strict    # enhanced envsubst with defaults & validation
```

### Temporary HTTP/HTTPS Server, Upload & Webhook Echo (`webserver` / `lbws`)

Read-only `python3 -m http.server` compatibility by default; add `-u/--upload` for browser drag-and-drop and `curl -F/-T` uploads, `--qr` for a crisp 1:1 terminal QR code, `--echo` for webhook request inspection, and `--tls` / `--auth` for ephemeral HTTPS and Basic Auth:

```bash
lbws -u --qr
lbws --echo --echo-status 200 9000
lbws --tls --auth admin:secret 8443
```

### SSL Batch Expiry Check & TLS Host Scanning (`ssl` / `lbssl`)

```bash
lbssl check -f domains.txt --warn-days 30   # concurrent expiry check (exits 1 on alert)
lbssl match server.crt server.key           # verify cert & private key match
lbssl host www.baidu.com                    # scan TLS protocols & cipher ratings
```

### Terminal Image Display & Offline IP Geolocation (`imgcat` / `ipgeo`)

```bash
lbimg photo.jpg                  # OSC 1337 / Kitty inline images with halfblock / ascii fallback
lbip 8.8.8.8 2400:3200::1        # pure-Go qqwry.ipdb lookup for IPv4 & IPv6
```

### Chinese Offline Data (`idcard` / `date lunar` / `cnnum` / `plate`)

```bash
lbid validate 11010519491231002X
lbdate lunar 2025-01-29
lbcn 12345.67 -u
lbplate 湘A
```

## Shell Integration

`lingbox shell install` adds the `lb` alias, short `lb*` aliases for all 36
functional subcommands (such as `lbcp`, `lbws`, `lbip`, `lbqr`), and loads tab
completion in your login shell's startup file (`~/.bashrc`, `~/.zshrc`, or
`~/.config/fish/config.fish`). The install script runs this automatically; for
Homebrew or standalone binary installs, run it once yourself:

```bash
# Install lb, all subcommand aliases, and tab completion
lingbox shell install

# Install only lb and tab completion (skip subcommand aliases)
lingbox shell install --no-aliases

# Print the full alias mapping table
lingbox shell aliases
```

The snippet is written between marker comments, so running it again after an
upgrade updates it in place instead of adding a duplicate copy. Use
`--dry-run` to preview the result, `--shell bash|zsh|fish` to override shell
detection, `--rc <file>` to target a specific file, and
`lingbox shell uninstall` to remove everything cleanly.

If you manage your rc files yourself, completion is also available directly
(Cobra generates it):

```bash
# Bash
source <(lingbox completion bash)

# Zsh (after compinit has run)
source <(lingbox completion zsh)

# Fish
lingbox completion fish | source

# PowerShell
lingbox completion powershell | Out-String | Invoke-Expression
```

After enabling, type `lb con<Tab>` to auto-complete to `convert`.

## Cross-Platform Support

This tool is written in pure Go (no cgo), so it compiles to a single, static
self-contained binary with no external library dependencies. It builds
out-of-the-box for any platform:
- Windows
- macOS
- Linux

## Release Process

To create a new release, tag the commit and push:

```bash
git tag v1.0.0
git push origin v1.0.0
```

This will automatically trigger GitHub Actions to:
1. Build native binaries for Linux (x86-64, ARM64), Windows (x86-64), and macOS (x86-64, ARM64)
2. Generate release notes from commits between tags
3. Create a GitHub release with all binaries attached

## Quick Reference

See [docs/commands_en.md](docs/commands_en.md) for full details and examples. Run `lingbox shell aliases` to print all aliases.

| Command | Alias | Description | Example |
|---------|-------|-------------|---------|
| `base` | `lbbase` | Base converter | `lbbase FF -f hex` |
| `base64` | `lbb64` | Base64 encode/decode | `lbb64 -e 'Hello'` |
| `bcrypt` | `lbbc` | Password hashing | `lbbc -g mypass` |
| `bmi` | `lbbmi` | BMI calculator | `lbbmi 170 65` |
| `cnnum` | `lbcn` | Chinese numerals & uppercase RMB | `lbcn 123 -u` |
| `color` | `lbcol` | Color converter | `lbcol '#FF0000'` |
| `convert` | `lbconv` | JSON/YAML/CSV/Markdown conversion | `lbconv -i data.json -o data.yaml` |
| `copy` | `lbcp` | Copy to clipboard (native + SSH OSC 52) | `cat file.txt \| lbcp` |
| `cron` | `lbcron` | Cron explainer and next runs | `lbcron '*/5 * * * *'` |
| `date` | `lbdate` | Date, timestamp & lunar calendar | `lbdate lunar 2025-01-29` |
| `dbf` | `lbdbf` | dBase/FoxPro table reader | `lbdbf view 客户.dbf` |
| `dns` | `lbdns` | Pure-Go DNS/DoH lookup & resolver compare | `lbdns example.com --compare` |
| `envtmpl` | `lbenv` | Template expansion, `.env` diff & masked show | `lbenv show -g DB_` |
| `hash` | `lbhash` | Hash/HMAC (md5, sha*, sm3, crc32) | `lbhash -a sha256 abc` |
| `httpbench` | `lbbench` | Lightweight concurrent HTTP/HTTPS load tester | `lbbench https://example.com -n 100 -c 10` |
| `idcard` | `lbid` | Chinese ID card validation & generation | `lbid validate 11010519491231002X` |
| `imgcat` | `lbimg` | Terminal image display | `lbimg photo.jpg` |
| `ipcalc` | `lbipc` | IPv4 subnet calculator | `lbipc 192.168.0.1/24` |
| `ipgeo` | `lbip` | IPv4/IPv6 geolocation lookup (qqwry.ipdb) | `lbip 8.8.8.8` |
| `json` | `lbjson` | JSON format & verify | `lbjson format data.json` |
| `jwt` | `lbjwt` | JWT decode and verification | `lbjwt --secret s <token>` |
| `logview` | `lblog` | JSON/logfmt log colorizer, filter & stats | `tail -f app.log \| lblog --level warn` |
| `otp` | `lbotp` | TOTP/HOTP generation | `lbotp JBSWY3DPEHPK3PXP` |
| `password` | `lbpwd` | Password generator | `lbpwd -l 24 -c 5` |
| `plate` | `lbplate` | License plate lookup | `lbplate 湘` |
| `ports` | `lbports` | Local listening ports & TCP state/IP connection stats | `lbports stats 80 -i` |
| `probe` | `lbprobe` | TCP ping, port scan & HTTP timing breakdown | `lbprobe https://example.com` |
| `qrcode` | `lbqr` | QR code generation | `lbqr 'text' -o qr.png` |
| `qrdecode` | `lbqrd` | QR code decoding | `lbqrd qr.png` |
| `sdiff` | `lbsdiff` | Semantic diff for JSON/YAML/TOML/INI/`.env` | `lbsdiff prod.yaml staging.yaml` |
| `ssl` | `lbssl` | SSL certificate inspection & TLS scan | `lbssl host www.baidu.com` |
| `text` | `lbtxt` | Text case/escape/stats | `lbtxt snake 'Hello World'` |
| `unicode` | `lbuni` | Unicode encoder/decoder | `lbuni -e '你好'` |
| `url` | `lburl` | URL encode/decode | `lburl -e 'hello world'` |
| `uuid` | `lbuuid` | UUID generation | `lbuuid -n 5 -t v7` |
| `webserver` | `lbws` | Temporary HTTP server & file upload | `lbws -u --qr` |

Full help: `lingbox <command> --help` · Full manual: [docs/commands_en.md](docs/commands_en.md)

## License

Apache License 2.0
