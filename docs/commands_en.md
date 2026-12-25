# lingbox Command Reference

[← Back to README](../README_en.md) · [中文](commands.md)

Detailed flags and examples for every `lingbox` subcommand. Run `lingbox shell aliases` to print the full `lb*` alias table.

## Table of Contents

- **General**: [General Help](#general-help)
- **Encoding & Security**: [URL Encoding/Decoding](#url-encodingdecoding) · [Base64 Encoding/Decoding](#base64-encodingdecoding) · [Hashing (hash)](#hashing-hash) · [JWT Decoding (jwt)](#jwt-decoding-jwt) · [One-Time Passwords (otp)](#one-time-passwords-otp) · [BCrypt Password Hashing](#bcrypt-password-hashing) · [Unicode Encoding/Decoding](#unicode-encodingdecoding)
- **Generators & Calculators**: [Password Generation](#password-generation) · [UUID Generation](#uuid-generation) · [QR Code Generation](#qr-code-generation) · [QR Code Decoding (qrdecode)](#qr-code-decoding-qrdecode) · [Color Conversion](#color-conversion)
- **Formats, Logs & Config**: [Format Conversion (convert)](#format-conversion-convert) · [JSON Tools (json)](#json-tools-json) · [Text Transforms (text)](#text-transforms-text) · [DBF File Reading (dbf)](#dbf-file-reading-dbf) · [Structured Log Viewer & Stats (logview)](#structured-log-viewer--stats-logview--logfmt--log) · [Semantic Config Diff (sdiff)](#semantic-config-diff-sdiff) · [Environment Templates & .env Utilities (envtmpl)](#environment-templates--env-utilities-envtmpl--dotenv--envsubst)
- **Date, Time & Scheduling**: [Date & Timestamp (date)](#date--timestamp-date) · [Chinese Lunar Calendar (date lunar)](#chinese-lunar-calendar-date-lunar) · [Cron Expressions (cron)](#cron-expressions-cron)
- **Terminal & Chinese Utilities**: [Terminal Image Display (imgcat)](#terminal-image-display-imgcat) · [Clipboard Copy (copy / clip)](#clipboard-copy-copy--clip) · [Chinese Numerals (cnnum)](#chinese-numerals-cnnum) · [Chinese ID Card (idcard)](#chinese-id-card-idcard) · [License Plate Lookup (plate)](#license-plate-lookup-plate)
- **Network & Ops**: [SSL Certificate Tools (ssl)](#ssl-certificate-tools-ssl) · [IPv4/IPv6 Subnet & CIDR Tools (ipcalc)](#ipv4ipv6-subnet-calculator--cidr-tools-ipcalc) · [Temporary Web Server (webserver)](#temporary-web-server-webserver) · [IP Geolocation (ipgeo)](#ip-geolocation-ipgeo) · [Network Connectivity Probe (probe)](#network-connectivity-probe-probe--tcping) · [DNS Lookup & Multi-Resolver Compare (dns)](#dns-lookup--multi-resolver-compare-dns--dig) · [Lightweight HTTP Load Tester (httpbench)](#lightweight-http-load-tester-httpbench--bench) · [Local Listening Ports & Connection Stats (ports)](#local-listening-ports--connection-stats-ports)

## General Help

```bash
./lingbox --help
```

## URL Encoding/Decoding

```bash
# Encode a URL string
./lingbox url -e 'hello world'
# Output: hello+world

# Decode a URL string
./lingbox url -d 'hello+world'
# Output: hello world
```

## Base64 Encoding/Decoding

```bash
# Encode a string to Base64
./lingbox base64 -e 'Hello World'
# Output: SGVsbG8gV29ybGQ=

# Decode a Base64 string
./lingbox base64 -d 'SGVsbG8gV29ybGQ='
# Output: Hello World

# Use URL-safe Base64 (flag placement matters: -u before -e)
./lingbox base64 -u -e 'test+/string'
```

## Hashing (hash)

```bash
# Default: SHA-256
./lingbox hash abc
# Output: sha256  ba7816bf8f01cfea414140de5dae2223...

# Several algorithms at once
./lingbox hash -a md5,sm3 abc

# Hash a file (streamed, not read into memory)
./lingbox hash -f archive.zip -a sha256

# HMAC (key required)
./lingbox hash -a hmac-sha256 -k secret 'message'

# Read from stdin
echo -n abc | ./lingbox hash -a sha1
```

## JWT Decoding (jwt)

```bash
# Decode the header and payload without verifying the signature
./lingbox jwt 'eyJhbGciOiJIUzI1NiIs...'

# Verify an HS256 token
./lingbox jwt --secret mysecret 'eyJhbGciOiJIUzI1NiIs...'

# Verify RS*/PS*/ES* with a PEM public key, certificate, or private key
./lingbox jwt --public-key public.pem 'eyJhbGciOiJSUzI1NiIs...'

# Read the token from stdin
cat token.txt | ./lingbox jwt --secret mysecret
```

## One-Time Passwords (otp)

```bash
# Current TOTP code (6 digits, 30-second period)
./lingbox otp JBSWY3DPEHPK3PXP

# 8 digits with a 60-second period
./lingbox otp -d 8 --period 60 JBSWY3DPEHPK3PXP

# Deterministic TOTP (Unix seconds)
./lingbox otp --at 59 -d 8 GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ
# Output: 94287082

# HOTP
./lingbox otp --counter 5 JBSWY3DPEHPK3PXP

# otpauth:// URI (e.g. decoded from an authenticator QR code)
./lingbox otp 'otpauth://totp/ACME:alice?secret=JBSWY3DPEHPK3PXP&issuer=ACME'
```

## BCrypt Password Hashing

```bash
# Generate a bcrypt hash
./lingbox bcrypt -g mypassword
# Output: $2a$12$...

# Verify a password against a hash
./lingbox bcrypt -v mypassword '$2a$12$...'
```

## QR Code Generation

```bash
# Generate a QR code (default: qrcode.png, 300x300)
./lingbox qrcode 'https://example.com'

# Custom output file and size
./lingbox qrcode 'Hello World' -o mycode.png -s 500

# Different format
./lingbox qrcode 'Test' -o mycode.jpg -f JPG
```

## QR Code Decoding (qrdecode)

```bash
# Decode a QR code image
./lingbox qrdecode qrcode.png

# Decode from stdin
cat qrcode.png | ./lingbox qrdecode
```

## Password Generation

```bash
# Generate a 16-character password (default)
./lingbox password

# Generate a 24-character password
./lingbox password -l 24

# Generate multiple passwords
./lingbox password -c 5

# Generate digits-only password
./lingbox password -d

# Generate uppercase-only password
./lingbox password -u

# Generate password without special characters
./lingbox password -n
```

## UUID Generation

```bash
# Generate a v4 UUID (default)
./lingbox uuid

# Generate 5 UUIDs
./lingbox uuid -n 5

# Generate UUID v7 (time-ordered, sortable)
./lingbox uuid -t v7

# Generate UUID v1 (time-based)
./lingbox uuid -t v1
```

## Format Conversion (convert)

Convert between JSON, YAML, TOML, INI, `.env`, CSV, and Markdown with a
pandoc-style `-i`/`-o`/`-f`/`-t` interface. The input format is taken from `-f`
or the `-i` file extension (or auto-detected from stdin when `-f` is omitted);
the target format comes from `-t`, or is guessed from the `-o` extension.

Input formats: `json`, `yaml`/`yml`, `toml`, `ini`, `env`, `csv`. Output
formats: `json`, `yaml`, `toml`, `ini`, `env`, `csv`, `markdown`.

CSV output requires an array of objects (first row = header) or an array of
scalar values. Markdown output also accepts a scalar array (bullet list) and a
top-level object (key/value table). Nested objects and arrays inside cells are
encoded as compact JSON strings. CSV input uses the first row as the header;
cells stay strings (no type inference). `.env` files (`.env`, `.env.*`) are
recognized automatically, and nested objects are flattened with `_` when
rendering to `env`.

```bash
# Convert JSON to YAML (target format guessed from -o extension)
./lingbox convert -i data.json -o data.yaml

# Convert between TOML, INI, and .env
./lingbox convert -i config.toml -t json
./lingbox convert -i .env -t yaml
./lingbox convert -i app.ini -o app.toml

# CSV to Markdown
./lingbox convert -i data.csv -t markdown

# JSON to CSV
./lingbox convert -i data.json -o data.csv

# From stdin (auto-detected, or specify -f explicitly)
cat data.json | ./lingbox convert -t yaml
cat .env | ./lingbox convert -f env -t json
curl -s https://api.example.com/data | ./lingbox convert -o out.yaml

# Markdown table output
./lingbox convert -i data.yaml -o table.md
```

## JSON Tools (json)

```bash
# Format (re-indent) JSON; key order is preserved
./lingbox json format data.json
cat data.json | ./lingbox json format --indent 4

# Sort keys and/or collapse to a single line
cat data.json | ./lingbox json format --sort-keys --compact

# Validate JSON syntax (exits 1 on failure with line/column)
./lingbox json verify data.json
cat data.json | ./lingbox json verify -q   # silent on success

# Lightweight path extraction (jq-like syntax; exits 1 if not found)
cat pod.json | ./lingbox json get .metadata.name -r
./lingbox json get '.items[].metadata.name' pods.json -c
./lingbox json get '.items[-1].id' data.json -r
./lingbox json get '.metadata.labels["app.kubernetes.io/name"]' pod.json -r
```

## Date & Timestamp (date)

```bash
# Add or subtract days
./lingbox date add 2026-01-01 10
./lingbox date add 2026-01-01 -- -30

# Difference between two dates or datetimes
./lingbox date diff 2026-01-01 2026-07-26
./lingbox date diff "2026-01-01 12:00:00" "2026-01-02 14:30:00"

# Unix seconds or milliseconds (auto-detected) in any timezone
./lingbox date ts 1735689600
./lingbox date ts 1735689600000 --tz UTC

# RFC3339 or local date strings
./lingbox date ts --tz Asia/Shanghai '2025-01-01 08:00:00'

# Current time
./lingbox date ts
```

## Chinese Lunar Calendar (date lunar)

```bash
# Solar to lunar (default: today)
./lingbox date lunar 2025-01-29
# Lunar: 2025年正月初一 / 乙巳年 / 蛇

# Lunar to solar; --leap selects the leap month
./lingbox date lunar --lunar 2025-01-01
./lingbox date lunar --lunar 2025-06-01 --leap

# The 24 solar terms of a year
./lingbox date lunar --terms --year 2025

# Machine-readable details
./lingbox date lunar --json 2025-01-29
```

Supported year range: 1900–2100.

## Cron Expressions (cron)

Accepts standard 5-field expressions, 6-field expressions with a leading
seconds field, 7-field Quartz expressions with a trailing year, common `@`
macros, and Quartz day modifiers (`L`, `L-n`, `nW`, `dowL`, `dow#n`).

```bash
# Explain the expression and list the next 5 runs
./lingbox cron '*/5 * * * *'
./lingbox cron '0 9 * * MON-FRI' -n 10

# Six-field (seconds) and seven-field Quartz (seconds + year) expressions
./lingbox cron '30 * * * * *'
./lingbox cron '0 0 12 * * ? 2027'

# Quartz day modifiers (last day, nearest weekday, last/nth weekday of month)
./lingbox cron '0 0 L * *' -n 3
./lingbox cron '0 9 15W * ?' -n 3
./lingbox cron '0 10 ? * MON#3' -n 3

# Macros work too
./lingbox cron '@daily'

# Deterministic output for scheduling checks
./lingbox cron '0 0 1 * *' --from 2026-01-01T00:00:00Z --tz UTC -n 3

# Detect colliding trigger times across multiple cron expressions
./lingbox cron overlap '*/15 * * * *' '*/20 * * * *' --window 24h
./lingbox cron overlap '0 * * * *' '1 * * * *' --within 2m --window 12h
./lingbox cron overlap '0 2 * * *' '0 2 * * 0' --window 14d --json
```

## Unicode Encoding/Decoding

```bash
# Encode Chinese characters to \uXXXX
./lingbox unicode -e '你好世界'
# Output: 你好世界

# Decode \uXXXX back to text
./lingbox unicode -d '你好世界'
# Output: 你好世界

# Auto-detect mode (encodes if plain text, decodes if \uXXXX)
./lingbox unicode '你好'
```

## Text Transforms (text)

```bash
# Case conversions
./lingbox text snake "Hello World"     # hello_world
./lingbox text camel hello_world       # helloWorld
./lingbox text kebab "XMLHttpRequest"  # xml-http-request
./lingbox text slug "Hello, World!"    # hello-world

# Escapes
./lingbox text html-encode '<a href="x">'
./lingbox text json-unescape 'hello\nworld'
./lingbox text fullwidth ABC123        # ＡＢＣ１２３

# Statistics: characters, bytes, words, lines, CJK, reading time
./lingbox text stats "Hello 世界"

# Read from stdin
echo 'Hello World' | ./lingbox text snake
```

## Chinese Numerals (cnnum)

```bash
# Lowercase Chinese numerals (default)
./lingbox cnnum 123               # 一百二十三
./lingbox cnnum 100000001         # 一亿零一

# Financial uppercase form
./lingbox cnnum --style upper 123 # 壹佰贰拾叁
./lingbox rmb 123                 # 壹佰贰拾叁 (rmb alias default)

# Auto-detect the reverse direction
./lingbox cnnum 壹佰贰拾叁        # 123
./lingbox cnnum 一万亿            # 1000000000000

# Decimals and negatives
./lingbox cnnum -12.30            # 负十二点三零
./lingbox cnnum 零点零五          # 0.05

# From stdin
echo 123 | ./lingbox cnnum
```

## Chinese ID Card (idcard)

```bash
# Validate 18-digit and 15-digit numbers
./lingbox idcard validate 11010519491231002X
./lingbox idcard validate 110105491231002

# Strict mode rejects unknown/historical region codes
./lingbox idcard validate --strict 11010519491231002X

# Generate synthetic test numbers
./lingbox idcard generate
./lingbox idcard generate --region 310104 --birth 1985-06-15 --gender female -n 5
./lingbox idcard generate --json
```

Validation covers format, birth date, gender, checksum, and the region name.
Region data is embedded (current county-level codes, derived from
[modood/Administrative-divisions-of-China](https://github.com/modood/Administrative-divisions-of-China),
WTFPL), so old IDs using historical divisions produce a warning unless
`--strict` is used.

Generated numbers are synthetic and intended for form testing only. They may
coincidentally match a real person's number; do not use them as a real
identity.

## Color Conversion

```bash
# Named color
./lingbox color 'red'
# Output: Hex, RGB, HSL, and name

# Hex input
./lingbox color '#FF0000'

# RGB input
./lingbox color 'rgb(255, 0, 0)'

# HSL input
./lingbox color 'hsl(0, 100%, 50%)'

# Multi-word named color
./lingbox color 'dark gray'
./lingbox color 'light yellow'
```

## Terminal Image Display (imgcat)

Display images directly in the terminal. Default renderer is OSC 1337 (iTerm2
protocol), which produces lossless output and is supported by iTerm2, WezTerm,
Warp, kaku, kitty (compat mode), VS Code terminal, and many others.

```bash
# Display an image (auto-detect best renderer)
./lingbox imgcat photo.jpg

# Specify output width in character columns
./lingbox imgcat photo.png -w 60

# Force a specific renderer
./lingbox imgcat photo.jpg -r halfblock   # ANSI ▀ blocks (universal)
./lingbox imgcat photo.jpg -r iterm2      # OSC 1337 lossless (default)
./lingbox imgcat photo.jpg -r kitty       # Kitty native protocol
./lingbox imgcat photo.jpg -r ascii       # Grayscale ASCII art

# Read from stdin
cat photo.png | ./lingbox imgcat

# Browse multiple images interactively (arrows/space for next, q to quit)
./lingbox imgcat photo1.jpg photo2.jpg photo3.png

# Glob patterns are expanded automatically (useful in quoted arguments)
./lingbox imgcat "875*.png"
./lingbox imgcat photo1.jpg "screenshot-*.png"

```

## Clipboard Copy (copy / clip)

Copy files or standard input to your system clipboard, working seamlessly both locally and **over SSH** (like iTerm2's `it2copy`).

- **Over SSH**: automatically emits an OSC 52 terminal escape sequence so your local terminal writes directly to your local clipboard (supported by iTerm2, WezTerm, Kitty, Ghostty, Warp, Alacritty, VS Code terminal, with automatic `tmux` / GNU `screen` DCS passthrough).
- **Locally**: uses the native OS clipboard tool (`pbcopy`, `wl-copy`, `xclip`, `xsel`, or `clip.exe`), falling back to OSC 52 on headless machines.

```bash
# Pipe command output to the clipboard
cat app.yaml | ./lingbox copy

# Copy one or more files (alias: clip)
./lingbox copy ~/.ssh/id_ed25519.pub
./lingbox clip part1.txt part2.txt

# Trim trailing newlines (handy for paths, tokens, single-line output)
pwd | ./lingbox copy -t

# Force OSC 52 or native clipboard backend
./lingbox copy -m osc52 report.txt
./lingbox copy -m native report.txt

# Verbose mode (print copied byte count and backend to stderr)
cat token.txt | ./lingbox copy -v
```

> Note: In iTerm2, enable `Settings > General > Selection > Applications in terminal may access clipboard`. In `tmux`, enable `set -g allow-passthrough on`.

## SSL Certificate Tools (ssl)

### Inspecting a certificate file (ssl cert)

Parse and display detailed information about X.509 certificates: subject and
issuer, signature algorithm, public key and key strength, validity period
(including expired status), and extensions (SAN, key usages, SKI/AKI, OCSP,
CRL, policies).

```bash
# From a file (PEM or DER .crt)
./lingbox ssl cert server.crt
./lingbox ssl cert -f fullchain.pem

# Inline PEM content (single-line with \n escapes also works)
./lingbox ssl cert '-----BEGIN CERTIFICATE-----...'

# From stdin
cat cert.pem | ./lingbox ssl cert
```

### Scanning a remote host (ssl host)

Connect to a host and report the supported TLS protocol versions, the cipher
suites accepted per version (with INSECURE/WEAK ratings in red/yellow), and
the presented certificate's validity, trust status, and hostname match.

```bash
# Default port 443
./lingbox ssl host www.baidu.com

# Explicit port
./lingbox ssl host https://www.baidu.com:8443
./lingbox ssl host example.com:8443

# Per-handshake timeout (default 5s)
./lingbox ssl host www.baidu.com -t 10

# Quiet mode: no progress display (for batch/scripted use)
./lingbox ssl host www.baidu.com -q
```

Progress is shown by default on a terminal and written to stderr, so a
piped/redirected stdout always contains only the report. It is suppressed
automatically when stderr is not a terminal.

Notes: SSL 3.0 cannot be probed (Go's TLS client does not implement it), and
TLS 1.3 cipher suites are not individually negotiable, so they are reported
as a group.

### Batch certificate expiry check (ssl check)

Check multiple hosts concurrently and report each certificate's expiry date,
remaining days, and trust status, sorted by urgency. Exits with status `1` if
any host fails, is expired, or expires within `--warn-days` (default 30), making
it ready for CI or cron alerting.

```bash
# Check multiple domains
./lingbox ssl check example.com github.com:443

# Read hosts from a file (one per line, # comments ignored; -f - for stdin)
./lingbox ssl check -f domains.txt --warn-days 15 -c 20
cat domains.txt | ./lingbox ssl check -f - --json
```

### Matching a certificate and private key (ssl match)

Compare the public key in a PEM/DER certificate against a PEM/DER private key
(PKCS#8, PKCS#1 RSA, SEC1 EC, or Ed25519) and print both SPKI SHA-256
fingerprints. Exits with status `1` on mismatch.

```bash
./lingbox ssl match server.crt server.key
./lingbox ssl match fullchain.pem privkey.pem --json
```

### Converting between PEM and DER (ssl convert)

Convert X.509 certificates between PEM and DER formats (`-t pem|der`, or
inferred from `-o`).

```bash
./lingbox ssl convert cert.pem -o cert.der
./lingbox ssl convert cert.der -t pem
cat cert.der | ./lingbox ssl convert -t pem -o cert.pem
```

## License Plate Lookup (plate)

Query Chinese license plate codes by province or municipality. The argument
accepts the one-character abbreviation (湘), the full name (湖南省), or the
name without its administrative suffix (湖南).

```bash
# Query one province
./lingbox plate 湘
./lingbox plate 湖南省
./lingbox plate 湖南

# List all 31 provinces, paged (Enter: next page, q: quit)
./lingbox plate

# More provinces per page (interactive mode)
./lingbox plate -n 10

# Non-interactive: piped or redirected output prints everything at once
./lingbox plate | grep 湘
```

## IPv4/IPv6 Subnet Calculator & CIDR Tools (ipcalc)

IPv4 calculation is ported from [Krischan Jodies' ipcalc](http://jodies.de/ipcalc)
(v0.41), computing network, broadcast, Cisco wildcard mask, host range, and
binary breakdown. Also supports IPv6 CIDR calculation, CIDR containment/overlap
checks, and equal-sized subnet splitting (all with `--json` support).

```bash
# Basic calculation (defaults to /24 for IPv4 and /64 for IPv6)
./lingbox ipcalc 192.168.0.1/24
./lingbox ipcalc 2001:db8::1/64

# Dotted or wildcard (inverse) netmasks are recognized
./lingbox ipcalc 192.168.0.1/255.255.128.0
./lingbox ipcalc 192.168.0.1 0.0.63.255

# Subnets (second netmask > first) and supernets (second netmask < first)
./lingbox ipcalc 192.168.0.1 255.255.255.0 255.255.255.128
./lingbox ipcalc 10.0.0.1 255.255.255.0 255.255.0.0

# Deaggregate an address range into CIDR blocks
./lingbox ipcalc 192.168.1.10 - 192.168.2.5
./lingbox ipcalc 192.168.1.10 192.168.2.5 -r

# Split a network into subnets sized for the given host counts
./lingbox ipcalc 10.0.0.0/24 -s 100 50 25

# Split an IPv4/IPv6 CIDR into equal-sized /N subnets (--limit defaults to 256)
./lingbox ipcalc 10.0.0.0/24 --prefix 26
./lingbox ipcalc 2001:db8::/48 --prefix 52 --limit 16

# Check whether an IP or CIDR is contained in a parent CIDR (exits 1 if not)
./lingbox ipcalc --contains 10.0.0.0/8 10.1.2.3
./lingbox ipcalc --contains 2001:db8::/32 2001:db8:1::/48

# Check whether two or more CIDRs overlap (exits 1 if overlaps are found)
./lingbox ipcalc --overlap 10.0.0.0/16 10.0.1.0/24 192.168.0.0/16

# Print the natural class bit-count mask only
./lingbox ipcalc -c 192.168.0.1   # -> 24

# No binary display / no colors
./lingbox ipcalc 192.168.0.1/24 -b
./lingbox ipcalc 192.168.0.1/24 -n
```

Colors are enabled automatically on a terminal (respecting `NO_COLOR`) and can
be disabled with `-n`. The original's two stray debug lines ("WILDCARD" and
"INVALID NETMASK") are intentionally not reproduced.

## Temporary Web Server (webserver)

Serve the current directory over HTTP/HTTPS with the same interface as
`python3 -m http.server`: identical startup message, request log format,
directory listings, and error pages — plus optional file uploads, webhook
request inspection (`--echo`), ephemeral self-signed TLS (`--tls`), and HTTP
Basic Authentication (`--auth`).

```bash
# Serve ./ on port 8000 (default)
./lingbox webserver

# Serve a specific directory on a specific port
./lingbox webserver 8080
./lingbox webserver -d ~/public

# Bind to localhost only
./lingbox webserver -b 127.0.0.1

# Port 0 picks a free port (shown in the startup message)
./lingbox webserver 0

# Enable file uploads (browser drag-and-drop, curl -F, curl -T) with LAN QR code
./lingbox webserver -u --qr

# Enable uploads and overwrite existing files instead of renaming
./lingbox webserver -u --overwrite -d /tmp/inbox 8080

# Serve HTTPS with an ephemeral self-signed cert and Basic Auth
./lingbox webserver --tls --auth admin:secret --qr 8443

# Webhook / request inspection mode (dumps headers & body, echoes JSON)
./lingbox webserver --echo 9000
./lingbox webserver --echo --echo-status 502 --echo-delay 500ms 9000

# Upload via curl
curl -F "file=@report.tar.gz" http://127.0.0.1:8000/
curl -T report.tar.gz http://127.0.0.1:8000/
```

Serves files with MIME type detection, index.html support, percent-decoded
paths, and directory listings. Path traversal attempts ("..") are blocked.
With `-u/--upload`, files are streamed to a temporary file and renamed
atomically; duplicate filenames are renamed (`foo (1).txt`) unless
`--overwrite` is passed, and `/_upload` remains accessible even when
`index.html` exists. With `--tls`, an ephemeral ECDSA P-256 self-signed
certificate is generated in memory with `localhost` and local/LAN IP SANs.
With `--echo`, any method and path is accepted, JSON bodies are pretty-printed,
and `--echo-status`/`--echo-delay` can simulate errors or latency. Request logs
go to stderr in python's format; Ctrl-C stops the server gracefully ("Keyboard
interrupt received, exiting.").

## DBF File Reading (dbf)

Read dBase / FoxPro database table files (.dbf), including the common field
types (C/N/F/D/L/M/I/T/Y/B) and memo files (.fpt/.dbt).

```bash
# Show the file header, encoding, and fields
./lingbox dbf info 客户.dbf

# Browse records as an aligned table (CJK-aware)
./lingbox dbf view 客户.dbf -n 10

# Deleted records are hidden by default; show them with a * marker
./lingbox dbf view 客户.dbf --include-deleted

# Force an encoding (auto-detected from the language driver ID,
# defaulting to GBK)
./lingbox dbf view 客户.dbf -e gbk

# Export to CSV or typed JSON
./lingbox dbf export 客户.dbf -o 客户.csv
./lingbox dbf export 客户.dbf --json
```

Text encoding is auto-detected from the language driver ID (0x4D/0x7A = GBK)
and defaults to GBK when unset. Encrypted tables (encryption flag set) are
refused. Microsoft Access (.mdb/.accdb) is a different format and is not
supported.

## IP Geolocation (ipgeo)

Look up the region and ISP of IPv4 and IPv6 addresses using the qqwry.ipdb
database (纯真 IP 库 IPIP.net 格式标准版), sourced from
[metowolf/qqwry.ipdb](https://github.com/metowolf/qqwry.ipdb) (updated weekly).

The ~41 MB database is downloaded on first use into the user cache directory
(trying China-friendly mirrors first, then official CDNs) and reused offline
afterwards:

| Platform | Default database path |
|----------|-----------------------|
| macOS | `~/Library/Caches/ling-box/qqwry.ipdb` |
| Linux | `~/.cache/ling-box/qqwry.ipdb` (or `$XDG_CACHE_HOME/ling-box`) |
| Windows | `%LocalAppData%\ling-box\qqwry.ipdb` |

Any standard IPIP.net `.ipdb` database file can also be passed via `--db`.

```bash
# Single lookup (downloads the database on first use)
./lingbox ipgeo 8.8.8.8

# Multiple addresses (IPv4 and IPv6)
./lingbox ipgeo 114.114.114.114 2400:3200::1

# Structured JSON output (country, region, city, district, isp, country_code, etc.)
./lingbox ipgeo --json 8.8.8.8

# Force a database update
./lingbox ipgeo --update 8.8.8.8

# Use a custom .ipdb database file
./lingbox ipgeo --db /path/to/qqwry.ipdb 8.8.8.8
```

## Network Connectivity Probe (probe / tcping)

Combines TCP ping (`tcping`), concurrent multi-port scanning, and
`httpstat`-style HTTP/HTTPS connection timing breakdown without needing `nc`,
`telnet`, or `curl`. Supports `--json`.

```bash
# TCP ping (defaults to 4 probes; reports min/avg/p95/max RTT and loss)
./lingbox probe example.com:443 -c 5 -i 500ms

# Concurrent multi-port scan (comma-separated ports and inclusive ranges)
./lingbox probe example.com -p 22,80,443,3306,6379,8000-8005

# HTTP/HTTPS timing breakdown (DNS / TCP / TLS / TTFB / Transfer / Total)
./lingbox probe https://example.com
./lingbox probe https://api.example.com/health -H "Authorization: Bearer tok" -k --json
```

## DNS Lookup & Multi-Resolver Compare (dns / dig)

Pure-Go RFC 1035 DNS client (no `dig`/`nslookup` required) over UDP, TCP, and
DNS-over-HTTPS (DoH). Supports A, AAAA, CNAME, MX, TXT, NS, SOA, PTR, SRV, and
CAA records, plus concurrent comparison across public resolvers to spot
propagation delays or split-horizon differences.

```bash
# Basic queries (supports dig-style @server and positional record type)
./lingbox dns example.com
./lingbox dns example.com AAAA
./lingbox dns @8.8.8.8 example.com MX

# Reverse DNS lookup (auto-converts IPv4/IPv6 to in-addr.arpa / ip6.arpa)
./lingbox dns -t PTR 8.8.8.8

# Query over DoH (presets: ali, cloudflare, google, quad9; or custom https:// URL)
./lingbox dns example.com --doh cloudflare

# Compare across AliDNS, DNSPod, 114DNS, Cloudflare, and Google concurrently
./lingbox dns example.com --compare
./lingbox dns example.com AAAA --compare --json
```

## Lightweight HTTP Load Tester (httpbench / bench)

Concurrent HTTP/HTTPS benchmark reporting QPS, status code distribution,
P50/P90/P95/P99 latencies, and an ASCII latency histogram. Supports fixed
request count (`-n`) or duration (`-z`).

```bash
# 200 requests with 20 concurrent workers
./lingbox httpbench https://example.com -n 200 -c 20

# Run for a fixed 10-second duration
./lingbox httpbench http://127.0.0.1:8080/health -z 10s -c 16

# POST JSON with insecure TLS and JSON report output
./lingbox httpbench https://api.example.com/v1/echo -X POST \
  -H "Content-Type: application/json" -d '{"ok":true}' -k -n 50 --json
```

## Local Listening Ports & Connection Stats (ports)

Cross-platform view of local listening TCP/UDP ports, bound addresses, PIDs,
and process names, plus `ports stats` (aliases `stat`, `st`) to aggregate TCP
connections by state (`ESTABLISHED`, `TIME_WAIT`, `CLOSE_WAIT`, `LISTEN`, etc.)
and connected remote IPs for one or more local ports. Reads `/proc/net/*`
directly on Linux (no `ss`/`netstat`/`lsof` needed in minimal containers), uses
`lsof`/`netstat` on macOS, and `netstat`/`tasklist` on Windows.

```bash
# List all listening ports
./lingbox ports

# Check which process is listening on port 8080
./lingbox ports 8080

# Filter by process name or protocol
./lingbox ports -p nginx
./lingbox ports --tcp --json

# Count TCP connections by state for one or more ports (state summary by default)
./lingbox ports stats 80
./lingbox ports stats 80 443 8080
./lingbox ports stats 80,443

# Summarize all local TCP connections when no port is specified
./lingbox ports stats

# Include connected remote IPs and per-IP counts (Top 20 by default; --top 0 for all)
./lingbox ports stats 80 --ips
./lingbox ports stats 80 -i --top 0

# Filter by TCP state (supports shorthand like EST, TW, CW)
./lingbox ports stats 80 -i -s TIME_WAIT
./lingbox ports stats 80 -i -s est,tw

# Output machine-readable JSON
./lingbox ports stats 80 443 -i --json
```

## Structured Log Viewer & Stats (logview / logfmt / log)

Read JSON or logfmt log streams from stdin or a file, colorize severity levels
and timestamps, filter by minimum level (`--level`), structured fields
(`-f key=val` / `-f key!=val`), or substring (`-g`), or summarize level counts,
HTTP status codes, and top error messages with `--stats`.

```bash
# Live colorized log streaming
kubectl logs -f deploy/api | ./lingbox logview
tail -f app.log | ./lingbox logview --level warn

# Filter by structured fields (= and !=)
./lingbox logview app.log -f service=orders -f env!=dev

# Summarize levels, HTTP status codes, and top errors
./lingbox logview app.log --stats
./lingbox logview app.log --stats --json
```

## Semantic Config Diff (sdiff)

Compare two JSON, YAML, TOML, INI, or `.env` files semantically — ignoring key
order, comments, and whitespace — even across formats (e.g. JSON vs YAML).
Exits `0` when identical and `1` when differences exist.

```bash
# Compare structured config files
./lingbox sdiff prod.yaml staging.yaml
./lingbox sdiff config.json config.yaml
./lingbox sdiff .env.example .env

# Quiet exit-code check or JSON output
./lingbox sdiff -q a.toml b.toml
./lingbox sdiff a.yaml b.yaml --json
```

## Environment Templates & .env Utilities (envtmpl / dotenv / envsubst)

Enhanced `envsubst` replacement, `.env` diffing, and secret-masked environment
inspection:

- `render`: expands `$VAR`, `${VAR:-default}`, `${VAR-default}`, `${VAR:?err}`,
  `${VAR?err}`, and `$$`; supports `-e` `.env` files, `-D KEY=VAL` overrides,
  and `--strict` validation.
- `diff`: compares two `.env` files for missing, extra, and changed keys
  (masks sensitive values by default; `--keys-only` checks key parity only).
- `show`: prints process or `.env` variables sorted by key with automatic
  masking for `SECRET`/`TOKEN`/`PASSWORD`/`KEY`/etc.

```bash
# Render config templates with defaults and required checks
./lingbox envtmpl render config.tmpl.yaml -e .env -o config.yaml
cat deploy.yaml.tmpl | ./lingbox envtmpl render --strict -D TAG=v1.2.0

# Compare .env.example against .env
./lingbox envtmpl diff .env.example .env --keys-only

# Inspect environment variables safely (secrets masked)
./lingbox envtmpl show
./lingbox envtmpl show -g DB_
./lingbox envtmpl show .env --unmask
```
