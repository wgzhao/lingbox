// Package logview parses, filters, colorizes, and summarizes structured logs
// (JSON and logfmt) from streams or files.
package logview

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ANSI colors for terminal output.
const (
	ansiReset  = "\x1b[0m"
	ansiDim    = "\x1b[2m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiCyan   = "\x1b[36m"
	ansiBold   = "\x1b[1m"
)

// Level represents normalized log severity.
type Level int

const (
	LevelUnknown Level = iota
	LevelTrace
	LevelDebug
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)

// ParseLevel converts a level string or Pino/Bunyan numeric level into a Level.
func ParseLevel(s string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "all":
		return LevelUnknown, nil
	case "trace", "trc", "10":
		return LevelTrace, nil
	case "debug", "dbg", "20":
		return LevelDebug, nil
	case "info", "inf", "30":
		return LevelInfo, nil
	case "warn", "warning", "wrn", "40":
		return LevelWarn, nil
	case "error", "err", "50":
		return LevelError, nil
	case "fatal", "ftl", "panic", "critical", "crit", "60":
		return LevelFatal, nil
	default:
		return LevelUnknown, fmt.Errorf("unknown log level %q (supported: trace, debug, info, warn, error, fatal)", s)
	}
}

func (l Level) String() string {
	switch l {
	case LevelTrace:
		return "TRACE"
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	case LevelFatal:
		return "FATAL"
	default:
		return "INFO"
	}
}

// FieldFilter matches a structured log field against a value.
type FieldFilter struct {
	Key    string
	Value  string
	Negate bool
}

// ParseFieldFilter parses "key=value" or "key!=value".
func ParseFieldFilter(spec string) (FieldFilter, error) {
	if k, v, ok := strings.Cut(spec, "!="); ok {
		k = strings.TrimSpace(k)
		if k == "" {
			return FieldFilter{}, fmt.Errorf("empty field key in %q", spec)
		}
		return FieldFilter{Key: k, Value: v, Negate: true}, nil
	}
	if k, v, ok := strings.Cut(spec, "="); ok {
		k = strings.TrimSpace(k)
		if k == "" {
			return FieldFilter{}, fmt.Errorf("empty field key in %q", spec)
		}
		return FieldFilter{Key: k, Value: v}, nil
	}
	return FieldFilter{}, fmt.Errorf("invalid field filter %q (expected key=value or key!=value)", spec)
}

// Options configures stream processing.
type Options struct {
	Format   string // "auto" (default), "json", or "logfmt"
	MinLevel Level
	Fields   []FieldFilter
	Grep     string // case-insensitive substring match on raw line
	Color    bool
	Stats    bool
	Raw      bool // output matching lines unchanged (passthrough)
	JSONOut  bool // emit matched entries as JSONL (when !Stats)
}

// ParseFormat validates the --format flag value.
func ParseFormat(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "auto":
		return "auto", nil
	case "json":
		return "json", nil
	case "logfmt":
		return "logfmt", nil
	default:
		return "", fmt.Errorf("unknown format %q (supported: auto, json, logfmt)", s)
	}
}

// Entry is a single parsed structured log record.
type Entry struct {
	Raw     string            `json:"-"`
	Format  string            `json:"format"` // "json", "logfmt", "plain"
	Time    string            `json:"time,omitempty"`
	Level   Level             `json:"-"`
	LevelS  string            `json:"level,omitempty"`
	HasLvl  bool              `json:"-"`
	Message string            `json:"message,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
	Keys    []string          `json:"-"` // deterministic extra field order

	allFields map[string]string // includes consumed time/level/msg keys for filtering
}

// Stats summarizes a processed log stream.
type Stats struct {
	TotalLines   int            `json:"total_lines"`
	MatchedLines int            `json:"matched_lines"`
	ParsedJSON   int            `json:"parsed_json"`
	ParsedLogfmt int            `json:"parsed_logfmt"`
	PlainLines   int            `json:"plain_lines"`
	Levels       map[string]int `json:"levels"`
	StatusCodes  map[string]int `json:"status_codes,omitempty"`
	TopErrors    []ErrorCount   `json:"top_errors,omitempty"`
}

// ErrorCount pairs an error message with its occurrence count.
type ErrorCount struct {
	Message string `json:"message"`
	Count   int    `json:"count"`
}

// Process reads lines from r, filters and formats them to w (unless opts.Stats
// is set), and returns stream statistics.
func Process(r io.Reader, w io.Writer, opts Options) (*Stats, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024) // up to 4 MiB per log line

	stats := &Stats{
		Levels:      make(map[string]int),
		StatusCodes: make(map[string]int),
	}
	errMsgs := make(map[string]int)
	grepLower := strings.ToLower(opts.Grep)

	var jsonEnc *json.Encoder
	if opts.JSONOut && !opts.Stats && w != nil {
		jsonEnc = json.NewEncoder(w)
		jsonEnc.SetEscapeHTML(false)
	}

	for sc.Scan() {
		raw := sc.Text()
		if strings.TrimSpace(raw) == "" {
			continue
		}
		stats.TotalLines++
		entry := ParseLineWithFormat(raw, opts.Format)
		switch entry.Format {
		case "json":
			stats.ParsedJSON++
		case "logfmt":
			stats.ParsedLogfmt++
		default:
			stats.PlainLines++
		}

		if !matches(entry, opts.MinLevel, opts.Fields, grepLower) {
			continue
		}
		stats.MatchedLines++

		if entry.HasLvl {
			stats.Levels[entry.Level.String()]++
		} else {
			stats.Levels["OTHER"]++
		}
		for _, sk := range []string{"status", "status_code", "http_status", "code"} {
			if v, ok := entry.Fields[sk]; ok && len(v) == 3 && v[0] >= '1' && v[0] <= '5' {
				stats.StatusCodes[v]++
				break
			}
		}
		if entry.HasLvl && entry.Level >= LevelError {
			msg := entry.Message
			if msg == "" {
				msg = entry.Fields["error"]
			}
			if msg == "" {
				msg = entry.Fields["err"]
			}
			if msg != "" {
				errMsgs[msg]++
			}
		}

		if !opts.Stats && w != nil {
			switch {
			case opts.Raw:
				fmt.Fprintln(w, entry.Raw)
			case jsonEnc != nil:
				_ = jsonEnc.Encode(entry)
			default:
				fmt.Fprintln(w, FormatEntry(entry, opts.Color))
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	if len(errMsgs) > 0 {
		list := make([]ErrorCount, 0, len(errMsgs))
		for m, c := range errMsgs {
			list = append(list, ErrorCount{Message: m, Count: c})
		}
		slices.SortFunc(list, func(a, b ErrorCount) int {
			if c := cmp.Compare(b.Count, a.Count); c != 0 {
				return c
			}
			return cmp.Compare(a.Message, b.Message)
		})
		if len(list) > 10 {
			list = list[:10]
		}
		stats.TopErrors = list
	}
	if len(stats.StatusCodes) == 0 {
		stats.StatusCodes = nil
	}
	return stats, nil
}

// ParseLine parses a single line in auto mode (JSON, logfmt with a standard
// time/level/msg key, or plain text).
func ParseLine(raw string) Entry {
	return ParseLineWithFormat(raw, "auto")
}

// ParseLineWithFormat parses a single line according to format ("auto",
// "json", or "logfmt"). In "logfmt" mode, any all-key=value line is parsed as
// logfmt even without standard time/level/msg keys.
func ParseLineWithFormat(raw, format string) Entry {
	trimmed := strings.TrimSpace(raw)
	switch format {
	case "json":
		if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") {
			if e, ok := parseJSONLine(trimmed); ok {
				e.Raw = raw
				return e
			}
		}
	case "logfmt":
		if e, ok := parseLogfmtLine(trimmed, false); ok {
			e.Raw = raw
			return e
		}
	default: // "auto"
		if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") {
			if e, ok := parseJSONLine(trimmed); ok {
				e.Raw = raw
				return e
			}
		}
		if e, ok := parseLogfmtLine(trimmed, true); ok {
			e.Raw = raw
			return e
		}
	}
	return Entry{
		Raw:       raw,
		Format:    "plain",
		Message:   raw,
		Fields:    map[string]string{},
		allFields: map[string]string{},
	}
}

var (
	timeKeys  = map[string]bool{"time": true, "ts": true, "timestamp": true, "@timestamp": true, "t": true, "datetime": true}
	levelKeys = map[string]bool{"level": true, "lvl": true, "severity": true, "log.level": true}
	msgKeys   = map[string]bool{"msg": true, "message": true, "body": true}
)

func parseJSONLine(s string) (Entry, bool) {
	var m map[string]any
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil || len(m) == 0 {
		return Entry{}, false
	}
	e := Entry{
		Format:    "json",
		Fields:    make(map[string]string, len(m)),
		allFields: make(map[string]string, len(m)),
	}
	for k, v := range m {
		str := scalarString(v)
		e.allFields[k] = str
		lower := strings.ToLower(k)
		switch {
		case timeKeys[lower] && e.Time == "":
			e.Time = formatTimestamp(str)
		case levelKeys[lower] && !e.HasLvl:
			if lvl, err := ParseLevel(str); err == nil && lvl != LevelUnknown {
				e.Level = lvl
				e.LevelS = lvl.String()
				e.HasLvl = true
				continue
			}
			e.Fields[k] = str
			e.Keys = append(e.Keys, k)
		case msgKeys[lower] && e.Message == "":
			e.Message = str
		default:
			e.Fields[k] = str
			e.Keys = append(e.Keys, k)
		}
	}
	slices.Sort(e.Keys)
	return e, true
}

func parseLogfmtLine(s string, requireStandardKey bool) (Entry, bool) {
	pairs, ok := scanLogfmt(s)
	if !ok || len(pairs) == 0 {
		return Entry{}, false
	}
	if requireStandardKey {
		if len(pairs) < 2 {
			return Entry{}, false
		}
		// Require at least one recognized structured log key (time, level, or msg)
		// so plain text containing incidental key=val tokens is not rewritten.
		hasLogKey := false
		for _, kv := range pairs {
			lower := strings.ToLower(kv.k)
			if timeKeys[lower] || levelKeys[lower] || msgKeys[lower] {
				hasLogKey = true
				break
			}
		}
		if !hasLogKey {
			return Entry{}, false
		}
	}

	e := Entry{
		Format:    "logfmt",
		Fields:    make(map[string]string, len(pairs)),
		allFields: make(map[string]string, len(pairs)),
	}
	seenKey := make(map[string]bool, len(pairs))
	for _, kv := range pairs {
		e.allFields[kv.k] = kv.v
		lower := strings.ToLower(kv.k)
		switch {
		case timeKeys[lower] && e.Time == "":
			e.Time = formatTimestamp(kv.v)
		case levelKeys[lower] && !e.HasLvl:
			if lvl, err := ParseLevel(kv.v); err == nil && lvl != LevelUnknown {
				e.Level = lvl
				e.LevelS = lvl.String()
				e.HasLvl = true
				continue
			}
			if !seenKey[kv.k] {
				seenKey[kv.k] = true
				e.Keys = append(e.Keys, kv.k)
			}
			e.Fields[kv.k] = kv.v
		case msgKeys[lower] && e.Message == "":
			e.Message = kv.v
		default:
			if !seenKey[kv.k] {
				seenKey[kv.k] = true
				e.Keys = append(e.Keys, kv.k)
			}
			e.Fields[kv.k] = kv.v
		}
	}
	return e, true
}

type kvPair struct{ k, v string }

func scanLogfmt(s string) ([]kvPair, bool) {
	var out []kvPair
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= len(s) {
			break
		}
		kStart := i
		for i < len(s) && s[i] != '=' && s[i] != ' ' && s[i] != '\t' {
			i++
		}
		if i >= len(s) || s[i] != '=' || i == kStart {
			return nil, false
		}
		key := s[kStart:i]
		i++ // skip '='
		var val string
		if i < len(s) && s[i] == '"' {
			i++
			var vb strings.Builder
			closed := false
			for i < len(s) {
				if s[i] == '\\' && i+1 < len(s) {
					i++
					switch s[i] {
					case 'n':
						vb.WriteByte('\n')
					case 'r':
						vb.WriteByte('\r')
					case 't':
						vb.WriteByte('\t')
					case '"', '\\':
						vb.WriteByte(s[i])
					default:
						vb.WriteByte('\\')
						vb.WriteByte(s[i])
					}
					i++
					continue
				}
				if s[i] == '"' {
					i++
					closed = true
					break
				}
				vb.WriteByte(s[i])
				i++
			}
			if !closed {
				return nil, false
			}
			val = vb.String()
		} else {
			vStart := i
			for i < len(s) && s[i] != ' ' && s[i] != '\t' {
				i++
			}
			val = s[vStart:i]
		}
		out = append(out, kvPair{k: key, v: val})
	}
	return out, len(out) > 0
}

func matches(e Entry, minLevel Level, filters []FieldFilter, grepLower string) bool {
	if minLevel != LevelUnknown {
		if !e.HasLvl || e.Level < minLevel {
			return false
		}
	}
	if grepLower != "" && !strings.Contains(strings.ToLower(e.Raw), grepLower) {
		return false
	}
	for _, f := range filters {
		val, ok := e.allFields[f.Key]
		if !ok {
			lower := strings.ToLower(f.Key)
			switch {
			case levelKeys[lower] && e.HasLvl:
				val, ok = e.Level.String(), true
			case msgKeys[lower] && e.Message != "":
				val, ok = e.Message, true
			case timeKeys[lower] && e.Time != "":
				val, ok = e.Time, true
			}
		}
		matched := ok && strings.EqualFold(val, f.Value)
		if !matched && ok && levelKeys[strings.ToLower(f.Key)] && e.HasLvl {
			if wantLvl, err := ParseLevel(f.Value); err == nil && wantLvl == e.Level {
				matched = true
			}
		}
		if f.Negate {
			if matched {
				return false
			}
		} else if !matched {
			return false
		}
	}
	return true
}

// FormatEntry renders a parsed Entry into a concise, terminal-safe, optionally
// colorized line. Control characters and ANSI/OSC escape sequences in untrusted
// log content are sanitized.
func FormatEntry(e Entry, color bool) string {
	if e.Format == "plain" {
		return sanitizeTerminal(e.Raw)
	}
	wrap := func(s, code string) string {
		if !color || code == "" {
			return s
		}
		return code + s + ansiReset
	}

	var parts []string
	if e.Time != "" {
		parts = append(parts, wrap(sanitizeTerminal(e.Time), ansiDim))
	}
	if e.HasLvl {
		lvlStr := fmt.Sprintf("%-5s", e.Level.String())
		parts = append(parts, wrap(lvlStr, levelColor(e.Level)))
	}
	if e.Message != "" {
		parts = append(parts, wrap(sanitizeTerminal(e.Message), ansiBold))
	}
	for _, k := range e.Keys {
		v := sanitizeTerminal(e.Fields[k])
		if strings.ContainsAny(v, " \t") {
			v = strconv.Quote(v)
		}
		parts = append(parts, wrap(sanitizeTerminal(k)+"=", ansiCyan)+v)
	}
	return strings.Join(parts, " ")
}

// sanitizeTerminal replaces ASCII/C1 control characters (including ESC 0x1B)
// and non-printable / Unicode format (Cf, e.g. bidi U+202E) characters with
// visible escaped forms so untrusted log lines cannot inject terminal escape
// or bidi spoofing sequences.
func sanitizeTerminal(s string) string {
	isUnsafe := func(r rune) bool {
		return r < 0x20 || r == 0x7F || (r >= 0x80 && r <= 0x9F) || !unicode.IsPrint(r) || unicode.Is(unicode.Cf, r)
	}
	needs := false
	for _, r := range s {
		if isUnsafe(r) {
			needs = true
			break
		}
	}
	if !needs {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == 0x1B:
			b.WriteString(`\x1b`)
		case isUnsafe(r):
			if r <= 0xFF {
				fmt.Fprintf(&b, `\x%02x`, r)
			} else if r <= 0xFFFF {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				fmt.Fprintf(&b, `\U%08x`, r)
			}
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func levelColor(l Level) string {
	switch l {
	case LevelTrace, LevelDebug:
		return ansiDim
	case LevelInfo:
		return ansiGreen
	case LevelWarn:
		return ansiYellow
	case LevelError, LevelFatal:
		return ansiRed
	default:
		return ""
	}
}

// RenderStats formats Stats into a readable summary table.
func RenderStats(s *Stats) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Lines   : %d total, %d matched (json=%d, logfmt=%d, plain=%d)\n",
		s.TotalLines, s.MatchedLines, s.ParsedJSON, s.ParsedLogfmt, s.PlainLines)

	b.WriteString("\nLevels:\n")
	for _, lvl := range []string{"FATAL", "ERROR", "WARN", "INFO", "DEBUG", "TRACE", "OTHER"} {
		if c := s.Levels[lvl]; c > 0 {
			fmt.Fprintf(&b, "  %-6s %d\n", lvl, c)
		}
	}

	if len(s.StatusCodes) > 0 {
		b.WriteString("\nHTTP Status Codes:\n")
		codes := make([]string, 0, len(s.StatusCodes))
		for k := range s.StatusCodes {
			codes = append(codes, k)
		}
		slices.Sort(codes)
		for _, code := range codes {
			fmt.Fprintf(&b, "  [%s] %d\n", code, s.StatusCodes[code])
		}
	}

	if len(s.TopErrors) > 0 {
		b.WriteString("\nTop Errors:\n")
		for _, ec := range s.TopErrors {
			fmt.Fprintf(&b, "  [%d] %s\n", ec.Count, sanitizeTerminal(ec.Message))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func scalarString(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case json.Number:
		return x.String()
	case bool:
		return strconv.FormatBool(x)
	default:
		raw, err := json.Marshal(x)
		if err != nil {
			return fmt.Sprint(x)
		}
		return string(raw)
	}
}

func formatTimestamp(s string) string {
	if s == "" {
		return ""
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.Local().Format("15:04:05.000")
	}
	// Exact integer parsing for seconds, milliseconds, microseconds, nanoseconds.
	if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 1e9 {
		var t time.Time
		switch {
		case n >= 1e17: // nanoseconds
			t = time.Unix(0, n)
		case n >= 1e14: // microseconds
			t = time.UnixMicro(n)
		case n >= 1e11: // milliseconds
			t = time.UnixMilli(n)
		default: // seconds
			t = time.Unix(n, 0)
		}
		return t.Local().Format("15:04:05.000")
	}
	// Fractional epoch seconds (e.g. 1700000000.123456).
	if f, err := strconv.ParseFloat(s, 64); err == nil && f > 1e9 && f < 1e11 {
		sec := int64(f)
		nsec := int64((f - float64(sec)) * 1e9)
		return time.Unix(sec, nsec).Local().Format("15:04:05.000")
	}
	return s
}
