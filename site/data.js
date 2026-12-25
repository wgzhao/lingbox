window.LINGBOX_DATA = {
  repoSlug: "wgzhao/lingbox",
  installCmds: {
    brew: "brew tap wgzhao/tap\nbrew install lingbox\nlingbox shell install",
    script: "curl -fsSL raw.githubusercontent.com/wgzhao/lingbox/master/install.sh | bash",
    source: "go build -ldflags \"-s -w\" -trimpath -o lingbox .\n./lingbox shell install"
  },
  i18n: {
    zh: {
      pageTitle: "lingbox — 玲珑盒，离线优先的开发者工具集",
      navHighlights: "精选工具",
      navCommands: "命令速查",
      navInstall: "安装",
      navDocs: "完整手册",
      langBtn: "EN",
      heroBadge: "单一二进制 · 零外部依赖 · 离线优先",
      heroTitlePre: "把常用开发工具",
      heroTitleAccent: "装进一个终端",
      heroSubtitle: "lingbox（玲珑盒）是一款面向开发者与 SRE 的纯 Go CLI 工具集，内置 36 个高频实用子命令与 lb* 短别名，覆盖网络排查与压测、日志与语义 Diff、配置转换、SSH 剪贴板、终端图片/二维码与中国本土离线数据。",
      pillOffline: "离线优先",
      pillBinary: "单文件部署",
      pillAlias: "36 个 lb* 短别名",
      pillCross: "macOS / Linux / Windows",
      ctaInstall: "快速安装",
      ctaExplore: "浏览全部命令",
      copy: "复制",
      copied: "已复制",
      termFooterLeft: "提示：点击上方标签切换演示命令",
      highlightsKicker: "Highlights",
      highlightsTitle: "为什么选择 lingbox",
      highlightsDesc: "不堆砌冗长配置，单个静态二进制开箱即用。下面是最能提升开发与运维效率的核心工具。",
      commandsKicker: "Command Explorer",
      commandsTitle: "36 个子命令与 lb* 短别名",
      commandsDesc: "安装后可直接使用 lb* 短别名（如 lbcp、lbws、lbip），避免与系统命令冲突。支持按分类筛选和实时搜索。",
      searchPlaceholder: "搜索命令、别名或用途…",
      colAlias: "短别名",
      colCmd: "子命令",
      colCat: "分类",
      colDesc: "说明",
      colExample: "常用示例",
      emptyText: "没有匹配的命令，换个关键词试试。",
      installKicker: "Installation",
      installTitle: "一行命令安装，自动配置补全与别名",
      installDesc: "支持 Homebrew、安装脚本与源码构建。Bash、Zsh 和 Fish 三大主流 shell 均已原生支持。",
      tabBrew: "Homebrew（macOS / Linux）",
      tabScript: "安装脚本（install.sh）",
      tabSource: "源码构建（Go 1.26+）",
      noteBrew: "Homebrew 安装后执行一次 lingbox shell install，即可启用 lb* 短别名和 Tab 补全。",
      noteScript: "自动检测系统与架构、校验 SHA-256，并自动写入 shell 补全和 lb* 短别名（升级时原地更新，卸载时一并清理）。",
      noteSource: "需要 Go 1.26 或更高版本。如仅下载二进制文件，也可随时运行 lingbox shell aliases 单独安装或更新别名。",
      shellCardTitle: "Shell 集成（Bash / Zsh / Fish）",
      shellCardDesc: "所有补全与 lb* 别名统一放在独立的标记块内，反复运行不会重复写入；执行 lingbox shell uninstall 即可一键清理干净。",
      launcherCardTitle: "启动器集成（Alfred / uTools）",
      launcherCardDesc: "通过稳定的 lingbox tools --json 契约暴露工具元数据与机器可读结果。官方已提供 Alfred Workflow 与 uTools 插件。",
      footerLicense: "Apache-2.0 License",
      footerManual: "完整命令手册",
      footerReleases: "Releases",
      footerIssues: "Issues",
      catLabels: {
        all: "全部 (36)",
        encoding: "编解码与安全",
        format: "格式与文本",
        network: "网络与运维",
        terminal: "终端与图片",
        china: "中国本土数据",
        generator: "生成与计算"
      }
    },
    en: {
      pageTitle: "lingbox — Offline-first CLI Toolbox for Developers",
      navHighlights: "Highlights",
      navCommands: "Commands",
      navInstall: "Install",
      navDocs: "Docs",
      langBtn: "中文",
      heroBadge: "Single Binary · Zero Runtime Deps · Offline-first",
      heroTitlePre: "Everyday dev tools,",
      heroTitleAccent: "one crisp CLI",
      heroSubtitle: "lingbox is a fast pure-Go CLI toolbox for developers and SREs with 36 subcommands and short lb* aliases — covering network probing, DNS/DoH, load testing, log & semantic diff tools, SSL, temp HTTP/HTTPS server, SSH OSC 52 copy, inline images, and Chinese offline data.",
      pillOffline: "Offline-first",
      pillBinary: "Single binary",
      pillAlias: "36 lb* aliases",
      pillCross: "macOS / Linux / Windows",
      ctaInstall: "Quick Install",
      ctaExplore: "Explore Commands",
      copy: "Copy",
      copied: "Copied",
      termFooterLeft: "Tip: switch tabs above to preview commands",
      highlightsKicker: "Highlights",
      highlightsTitle: "Standout tools for daily terminal & ops work",
      highlightsDesc: "Fast, self-contained, and zero boilerplate. Core workflows developers and SREs reach for most.",
      commandsKicker: "Command Explorer",
      commandsTitle: "All 36 subcommands & lb* aliases",
      commandsDesc: "Short lb* aliases avoid shadowing system tools like date, base64, or hash. Filter by category or search live.",
      searchPlaceholder: "Search command, alias, or description…",
      colAlias: "Alias",
      colCmd: "Command",
      colCat: "Category",
      colDesc: "Description",
      colExample: "Example",
      emptyText: "No matching commands found. Try another keyword.",
      installKicker: "Installation",
      installTitle: "Install in one line, aliases included",
      installDesc: "Available via Homebrew, install.sh, or Go source. Full shell integration for Bash, Zsh, and Fish.",
      tabBrew: "Homebrew (macOS / Linux)",
      tabScript: "Install Script (install.sh)",
      tabSource: "From Source (Go 1.26+)",
      noteBrew: "Run lingbox shell install once after Homebrew install to enable lb* aliases and tab completion.",
      noteScript: "Detects OS/arch, verifies SHA-256 checksum, and configures shell completion plus lb* aliases automatically.",
      noteSource: "Requires Go 1.26+. Standalone binary users can run lingbox shell aliases anytime to install or refresh aliases.",
      shellCardTitle: "Shell Integration (Bash / Zsh / Fish)",
      shellCardDesc: "Completion and lb* aliases live inside one clean marker block so upgrades rewrite in place and lingbox shell uninstall removes everything atomically.",
      launcherCardTitle: "Launcher Integration (Alfred / uTools)",
      launcherCardDesc: "Exposes tool metadata and JSON outputs via lingbox tools --json. Ready-to-use adapters are included for Alfred and uTools.",
      footerLicense: "Apache-2.0 License",
      footerManual: "Command Reference",
      footerReleases: "Releases",
      footerIssues: "Issues",
      catLabels: {
        all: "All (36)",
        encoding: "Encoding & Security",
        format: "Formats & Text",
        network: "Network & Ops",
        terminal: "Terminal & Media",
        china: "Chinese Data",
        generator: "Generators & Calc"
      }
    }
  },
  demos: [
    {
      id: "probe",
      label: "lbprobe",
      copyCmd: "lbprobe https://example.com",
      lines: [
        '<span class="t-prompt">❯</span> <span class="t-cmd">lbprobe https://example.com</span>',
        '<span class="t-key">Status:</span> <span class="t-ok">200 OK</span> <span class="t-dim">(HTTP/2.0 · TLSv1.3)</span>',
        '<span class="t-key">DNS Lookup   :</span>   12.40 ms',
        '<span class="t-key">TCP Connect  :</span>   18.20 ms',
        '<span class="t-key">TLS Handshake:</span>   24.10 ms',
        '<span class="t-key">Server TTFB  :</span>   31.50 ms  <span class="t-val">Total: 88.60 ms</span>'
      ]
    },
    {
      id: "dns",
      label: "lbdns --compare",
      copyCmd: "lbdns example.com --compare",
      lines: [
        '<span class="t-prompt">❯</span> <span class="t-cmd">lbdns example.com --compare</span>',
        '<span class="t-key">AliDNS</span>      223.5.5.5:53    <span class="t-ok">NOERROR</span>  14.2ms  93.184.216.34',
        '<span class="t-key">DNSPod</span>      119.29.29.29:53 <span class="t-ok">NOERROR</span>  16.8ms  93.184.216.34',
        '<span class="t-key">Cloudflare</span>  1.1.1.1:53      <span class="t-ok">NOERROR</span>  22.1ms  93.184.216.34',
        '<span class="t-key">Google</span>      8.8.8.8:53      <span class="t-ok">NOERROR</span>  25.4ms  93.184.216.34',
        '<span class="t-ok">Consensus: consistent across all responding resolvers</span>'
      ]
    },
    {
      id: "ports",
      label: "lbports stats",
      copyCmd: "lbports stats 80 --ips",
      lines: [
        '<span class="t-prompt">❯</span> <span class="t-cmd">lbports stats 80 --ips</span>',
        '<span class="t-val">Port 80 (TCP) — Total: 156 (47 unique IPs)</span>',
        '  <span class="t-dim">STATE          COUNT</span>',
        '  <span class="t-ok">ESTABLISHED</span>    112',
        '  <span class="t-key">TIME_WAIT</span>      38',
        '  <span class="t-dim">CLOSE_WAIT</span>     5',
        '',
        '  <span class="t-dim">REMOTE IP          COUNT   STATES</span>',
        '  10.0.1.23          <span class="t-val">45</span>      ESTABLISHED: 35, TIME_WAIT: 10',
        '  10.0.1.88          <span class="t-val">28</span>      ESTABLISHED: 28'
      ]
    },
    {
      id: "webserver",
      label: "lbws -u --qr",
      copyCmd: "lbws -u --qr",
      lines: [
        '<span class="t-prompt">❯</span> <span class="t-cmd">lbws -u --qr</span>',
        '<span class="t-dim">Serving HTTP on 0.0.0.0 port 8000 ...</span>',
        '<span class="t-ok">Upload enabled</span> <span class="t-dim">(overwrite: false) — drag &amp; drop, POST -F file=@..., or PUT -T</span>',
        '<span class="t-key">URL:</span> <span class="t-val">192.168.50.123:8000</span>',
        '<span class="t-dim">Other URLs: 10.144.5.199:8000</span>',
        '<span class="t-dim">[inline 256×256 PNG QR rendered via OSC 1337 / Kitty]</span>'
      ]
    },
    {
      id: "copy",
      label: "lbcp",
      copyCmd: "cat id_ed25519.pub | lbcp -v",
      lines: [
        '<span class="t-prompt">❯</span> <span class="t-cmd">cat id_ed25519.pub | lbcp -v</span>',
        '<span class="t-ok">copied 104 bytes via osc52 (tmux passthrough)</span>',
        '',
        '<span class="t-dim"># Silent by default when piping (like pbcopy / it2copy)</span>',
        '<span class="t-prompt">❯</span> <span class="t-cmd">lbip 8.8.8.8 | lbcp</span>'
      ]
    },
    {
      id: "ipgeo",
      label: "lbip",
      copyCmd: "lbip 8.8.8.8",
      lines: [
        '<span class="t-prompt">❯</span> <span class="t-cmd">lbip 8.8.8.8</span>',
        '<span class="t-key">IP:</span>       <span class="t-val">8.8.8.8</span>',
        '<span class="t-key">Location:</span> 美国 Google DNS',
        '<span class="t-key">Database:</span> qqwry.ipdb <span class="t-dim">(cached locally, offline query)</span>'
      ]
    },
    {
      id: "lunar",
      label: "lbdate lunar",
      copyCmd: "lbdate lunar 2025-01-29",
      lines: [
        '<span class="t-prompt">❯</span> <span class="t-cmd">lbdate lunar 2025-01-29</span>',
        '<span class="t-key">Gregorian:</span> 2025-01-29',
        '<span class="t-key">Lunar:</span>     <span class="t-val">乙巳年 正月 初一</span>',
        '<span class="t-key">Zodiac:</span>    蛇 (Snake)'
      ]
    }
  ],
  highlights: [
    {
      icon: "📋",
      alias: "lbcp",
      cmd: "lbcp -v < ~/.ssh/id_ed25519.pub",
      zh: { title: "跨平台与 SSH OSC 52 剪贴板", desc: "本地走系统剪贴板，SSH 会话自动切换 OSC 52（支持 tmux / screen 透传），默认静默方便管道串联。" },
      en: { title: "Native & SSH OSC 52 Clipboard", desc: "Uses native OS clipboard locally and switches to OSC 52 over SSH (with tmux/screen passthrough). Silent by default." }
    },
    {
      icon: "📡",
      alias: "lbws",
      cmd: "lbws -u --qr 8080",
      zh: { title: "临时 HTTP/HTTPS 服务（上传 / 抓包 / 二维码）", desc: "支持拖拽与 curl 上传、终端 1:1 局域网二维码、--echo Webhook 抓包、--tls 临时 HTTPS 与 Basic Auth。" },
      en: { title: "Temp HTTP/HTTPS + Upload, Echo & QR", desc: "Drag-and-drop & curl uploads, inline 1:1 QR codes, --echo webhook inspection, ephemeral --tls HTTPS, and Basic Auth." }
    },
    {
      icon: "🔎",
      alias: "lbprobe",
      cmd: "lbprobe https://example.com",
      zh: { title: "零依赖网络排查与压测", desc: "集合 TCP 拨测、多端口扫描、HTTP 耗时拆解（lbprobe）、纯 Go DNS/DoH 多上游对比（lbdns）、端口监听与 TCP 状态/来源 IP 统计（lbports）及并发压测（lbbench）。" },
      en: { title: "Zero-Dep Network Probing & Bench", desc: "TCP ping, port scan, HTTP timing (lbprobe), pure-Go DNS/DoH compare (lbdns), listening ports & TCP state/IP stats (lbports), and load testing (lbbench)." }
    },
    {
      icon: "📊",
      alias: "lblog",
      cmd: "tail -f app.log | lblog --level warn",
      zh: { title: "结构化日志与配置语义 Diff", desc: "实时着色过滤 JSON/logfmt 日志并统计错误分布（lblog），跨格式语义对比配置文件（lbsdiff），增强版模板渲染（lbenv）。" },
      en: { title: "Log Viewer, Semantic Diff & Env Tools", desc: "Colorize & summarize JSON/logfmt logs (lblog), semantic config diff across formats (lbsdiff), and enhanced envsubst (lbenv)." }
    },
    {
      icon: "🔒",
      alias: "lbssl",
      cmd: "lbssl check -f domains.txt",
      zh: { title: "SSL 批量巡检、私钥匹配与 TLS 扫描", desc: "并发批量巡检域名证书到期（支持 CI 告警退出码）、校验证书与私钥匹配、PEM/DER 互转及 TLS 加密套件评级。" },
      en: { title: "SSL Batch Check, Match & TLS Scan", desc: "Concurrent cert expiry checks for CI/cron, cert/key matching, PEM/DER conversion, and full TLS cipher suite scanning." }
    },
    {
      icon: "🖼️",
      alias: "lbimg",
      cmd: "lbimg preview.png",
      zh: { title: "终端内联图片预览", desc: "支持 iTerm2、Kitty 图形协议，并在普通终端自动回退到 half-block 或 ASCII 字符画显示，支持多图交互浏览。" },
      en: { title: "Inline Terminal Images", desc: "Renders sharp images using iTerm2 or Kitty graphics protocols, with half-block and ASCII fallbacks plus multi-image browsing." }
    },
    {
      icon: "🌐",
      alias: "lbip",
      cmd: "lbip 114.114.114.114",
      zh: { title: "离线 IP 归属地与 IPv4/IPv6 CIDR", desc: "基于纯真库（qqwry.ipdb）离线查询 IPv4/IPv6 归属地；搭配 lbipc 计算子网、拆分前缀与检测 CIDR 重叠。" },
      en: { title: "Offline IP Geo & IPv4/IPv6 CIDR", desc: "Offline IPv4/IPv6 geolocation via qqwry.ipdb, paired with lbipc for subnetting, prefix splits, and CIDR overlap checks." }
    },
    {
      icon: "🔄",
      alias: "lbconv",
      cmd: "lbconv -i config.toml -t json",
      zh: { title: "七格式互转与轻量 JSON 提取", desc: "纯 Go 支持 JSON/YAML/TOML/INI/.env/CSV/Markdown 互转；lbjson get 提供无 jq 环境下的轻量路径提取。" },
      en: { title: "7-Format Converter & JSON Path Get", desc: "Convert between JSON, YAML, TOML, INI, .env, CSV, and Markdown; extract JSON fields without jq via lbjson get." }
    },
    {
      icon: "🏮",
      alias: "lbdate",
      cmd: "lbdate lunar 2025-01-29",
      zh: { title: "中国本土离线工具集", desc: "内置农历/二十四节气/干支生肖、15/18 位身份证校验与生成、车牌归属地以及人民币大写金额转换。" },
      en: { title: "Chinese Offline Utilities", desc: "Built-in lunar calendar & solar terms, ID card check/generate, license plate lookup, and financial RMB numerals." }
    }
  ],
  commands: [
    { alias: "lbbase", cmd: "base", cat: "generator", ex: "lbbase 255 --from 10 --to 16", zh: "二进制/八进制/十进制/十六进制转换", en: "Number base conversion (bin/oct/dec/hex)" },
    { alias: "lbb64", cmd: "base64", cat: "encoding", ex: "lbb64 -e 'hello'", zh: "Base64 编码与解码（支持 URL-safe）", en: "Base64 encode/decode (URL-safe supported)" },
    { alias: "lbbc", cmd: "bcrypt", cat: "encoding", ex: "lbbc -g 'secret'", zh: "BCrypt 密码哈希生成与校验", en: "Generate and verify bcrypt password hashes" },
    { alias: "lbbmi", cmd: "bmi", cat: "generator", ex: "lbbmi 175 70", zh: "身体质量指数（BMI）计算", en: "Calculate Body Mass Index" },
    { alias: "lbcn", cmd: "cnnum", cat: "china", ex: "lbcn 1234.56 -u", zh: "阿拉伯数字与中文数字/人民币大写互转", en: "Arabic ↔ Chinese numerals & RMB uppercase" },
    { alias: "lbcol", cmd: "color", cat: "format", ex: "lbcol '#22d3ee'", zh: "Hex、RGB、HSL 与颜色名互转", en: "Convert between Hex, RGB, HSL, and names" },
    { alias: "lbconv", cmd: "convert", cat: "format", ex: "lbconv -i config.toml -t yaml", zh: "JSON/YAML/TOML/INI/.env/CSV/Markdown 互转", en: "Convert JSON, YAML, TOML, INI, .env, CSV, Markdown" },
    { alias: "lbcp", cmd: "copy", cat: "terminal", ex: "echo hi | lbcp", zh: "跨平台剪贴板复制（支持 SSH OSC 52）", en: "Copy to clipboard (native + SSH OSC 52)" },
    { alias: "lbcron", cmd: "cron", cat: "network", ex: "lbcron overlap '*/15 * * * *' '*/20 * * * *'", zh: "Cron/Quartz 表达式解释与多任务冲突检查", en: "Cron/Quartz explainer, next runs & overlap check" },
    { alias: "lbdate", cmd: "date", cat: "china", ex: "lbdate lunar 2025-01-29", zh: "日期加减/差值、时间戳与农历/节气转换", en: "Date math, timestamps, and lunar calendar" },
    { alias: "lbdbf", cmd: "dbf", cat: "format", ex: "lbdbf info table.dbf", zh: "读取 dBase/FoxPro 表（支持 GBK/备注）", en: "Read dBase/FoxPro DBF tables & memos" },
    { alias: "lbdns", cmd: "dns", cat: "network", ex: "lbdns example.com --compare", zh: "纯 Go DNS/DoH 查询与多公共 DNS 并行对比", en: "Pure-Go DNS/DoH lookup & multi-resolver compare" },
    { alias: "lbenv", cmd: "envtmpl", cat: "format", ex: "lbenv render app.tmpl.yaml -e .env", zh: "模板变量渲染（增强 envsubst）、.env 对比与脱敏查看", en: "Template expansion, .env diff & secret-masked show" },
    { alias: "lbhash", cmd: "hash", cat: "encoding", ex: "lbhash -a sha256 file.bin", zh: "MD5、SHA-1/2、SM3、CRC32 与 HMAC 摘要", en: "MD5, SHA-1/2, SM3, CRC32 & HMAC digests" },
    { alias: "lbbench", cmd: "httpbench", cat: "network", ex: "lbbench https://example.com -n 200 -c 20", zh: "轻量并发 HTTP/HTTPS 压测（QPS/P99/直方图）", en: "Lightweight HTTP/HTTPS load tester (QPS & histogram)" },
    { alias: "lbid", cmd: "idcard", cat: "china", ex: "lbid generate", zh: "15/18 位身份证号校验与测试号生成", en: "Validate or generate Chinese ID card numbers" },
    { alias: "lbimg", cmd: "imgcat", cat: "terminal", ex: "lbimg logo.png", zh: "终端内联图片显示（iTerm2/Kitty/ASCII）", en: "Display images inline in terminal" },
    { alias: "lbipc", cmd: "ipcalc", cat: "network", ex: "lbipc --overlap 10.0.0.0/16 10.0.1.0/24", zh: "IPv4/IPv6 子网计算、前缀拆分与 CIDR 包含/重叠检测", en: "IPv4/IPv6 subnetting, prefix split & CIDR overlap" },
    { alias: "lbip", cmd: "ipgeo", cat: "network", ex: "lbip 8.8.8.8", zh: "纯真 IP 库 IPv4/IPv6 离线归属地查询", en: "Offline IP geolocation (qqwry.ipdb)" },
    { alias: "lbjson", cmd: "json", cat: "format", ex: "lbjson get '.items[].name' data.json", zh: "JSON 格式化、语法校验与轻量路径提取", en: "Format, validate, and extract JSON paths" },
    { alias: "lbjwt", cmd: "jwt", cat: "encoding", ex: "lbjwt <token>", zh: "JWT 解码、声明检查与 HS/RS/PS/ES 验签", en: "Decode JWT claims & verify signatures" },
    { alias: "lblog", cmd: "logview", cat: "format", ex: "tail -f app.log | lblog --level warn", zh: "JSON/logfmt 日志实时着色、字段过滤与统计", en: "Colorize, filter, and summarize JSON/logfmt logs" },
    { alias: "lbotp", cmd: "otp", cat: "encoding", ex: "lbotp <base32-secret>", zh: "TOTP / HOTP 一次性动态密码生成", en: "Generate TOTP/HOTP one-time passwords" },
    { alias: "lbpwd", cmd: "password", cat: "generator", ex: "lbpwd -l 20", zh: "可定制字符集的安全随机密码生成", en: "Generate secure random passwords" },
    { alias: "lbplate", cmd: "plate", cat: "china", ex: "lbplate 粤A", zh: "中国车牌前缀归属地查询", en: "Look up Chinese license plate regions" },
    { alias: "lbports", cmd: "ports", cat: "network", ex: "lbports stats 80 443 --ips", zh: "本机监听端口查看与 TCP 状态/来源 IP 连接统计", en: "Local listening ports & TCP state/remote IP stats" },
    { alias: "lbprobe", cmd: "probe", cat: "network", ex: "lbprobe https://example.com", zh: "TCP 拨测、多端口扫描与 HTTP 建连耗时拆解", en: "TCP ping, multi-port scan & HTTP timing breakdown" },
    { alias: "lbqr", cmd: "qrcode", cat: "terminal", ex: "lbqr 'hello' -o qr.png", zh: "生成 PNG / JPG / GIF 二维码图片", en: "Generate QR code images (PNG/JPG/GIF)" },
    { alias: "lbqrd", cmd: "qrdecode", cat: "terminal", ex: "lbqrd qr.png", zh: "从二维码图片中解码提取文本", en: "Decode text from QR code images" },
    { alias: "lbsdiff", cmd: "sdiff", cat: "format", ex: "lbsdiff prod.yaml staging.yaml", zh: "JSON/YAML/TOML/INI/.env 语义配置对比", en: "Semantic diff for JSON/YAML/TOML/INI/.env" },
    { alias: "lbssl", cmd: "ssl", cat: "network", ex: "lbssl check -f domains.txt", zh: "X.509 证书查看、批量到期巡检、私钥匹配与 TLS 扫描", en: "Cert inspect, batch expiry check, key match & TLS scan" },
    { alias: "lbtxt", cmd: "text", cat: "format", ex: "lbtxt snake 'Hello World'", zh: "命名风格转换、转义、全半角与文本统计", en: "Case convert, escapes, width & text stats" },
    { alias: "lbuni", cmd: "unicode", cat: "encoding", ex: "lbuni -e '玲珑盒'", zh: "文本与 \\uXXXX Unicode 转义互转", en: "Encode/decode \\uXXXX Unicode escapes" },
    { alias: "lburl", cmd: "url", cat: "encoding", ex: "lburl -e 'a=1&b=2'", zh: "URL 字符串编码与解码", en: "Encode and decode URL strings" },
    { alias: "lbuuid", cmd: "uuid", cat: "generator", ex: "lbuuid -t v7 -n 5", zh: "批量生成 UUID（支持 v1 / v4 / v7）", en: "Bulk generate UUIDs (v1, v4, v7)" },
    { alias: "lbws", cmd: "webserver", cat: "network", ex: "lbws -u --tls --qr", zh: "临时 HTTP/HTTPS 服务（上传、Webhook 抓包、认证与二维码）", en: "Temp HTTP/HTTPS server (upload, echo, auth & QR)" }
  ]
};
