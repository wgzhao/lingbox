// Package envtmpl provides enhanced envsubst-style template rendering
// (${VAR:-default}, ${VAR:?error}, --strict), .env file diffing, and
// secret-masked environment inspection.
package envtmpl

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/wgzhao/lingbox/internal/convert"
)

// Lookup resolves an environment variable name to its value and presence.
type Lookup func(name string) (string, bool)

// Render expands $VAR and ${VAR...} expressions in tmpl using lookup.
// Supported syntax:
//   - $$              literal '$'
//   - $VAR / ${VAR}   variable value (errors when strict and unset)
//   - ${VAR:-def}     def if VAR is unset or empty (recursively expanded)
//   - ${VAR-def}      def if VAR is unset (recursively expanded)
//   - ${VAR:?msg}     error with msg if VAR is unset or empty
//   - ${VAR?msg}      error with msg if VAR is unset
func Render(tmpl string, lookup Lookup, strict bool) (string, error) {
	return renderDepth(tmpl, lookup, strict, 0)
}

func renderDepth(tmpl string, lookup Lookup, strict bool, depth int) (string, error) {
	if depth > 16 {
		return "", fmt.Errorf("variable expansion nesting too deep")
	}
	var b strings.Builder
	b.Grow(len(tmpl))

	i := 0
	for i < len(tmpl) {
		if tmpl[i] != '$' {
			b.WriteByte(tmpl[i])
			i++
			continue
		}
		if i+1 >= len(tmpl) {
			b.WriteByte('$')
			break
		}
		next := tmpl[i+1]
		if next == '$' {
			b.WriteByte('$')
			i += 2
			continue
		}
		if next == '{' {
			end := findClosingBrace(tmpl, i+2)
			if end < 0 {
				return "", fmt.Errorf("unclosed '${' at offset %d", i)
			}
			expr := tmpl[i+2 : end]
			val, err := evalBraceExpr(expr, lookup, strict, depth)
			if err != nil {
				return "", err
			}
			b.WriteString(val)
			i = end + 1
			continue
		}
		if isIdentStart(next) {
			j := i + 2
			for j < len(tmpl) && isIdentChar(tmpl[j]) {
				j++
			}
			name := tmpl[i+1 : j]
			val, ok := lookup(name)
			if !ok {
				if strict {
					return "", fmt.Errorf("undefined environment variable %q", name)
				}
				val = ""
			}
			b.WriteString(val)
			i = j
			continue
		}
		b.WriteByte('$')
		i++
	}
	return b.String(), nil
}

// findClosingBrace finds the matching '}' for a '${' starting at start,
// respecting nested '${...}' expressions and single/double quoted strings.
func findClosingBrace(s string, start int) int {
	depth := 1
	inSingle, inDouble := false, false
	for i := start; i < len(s); i++ {
		c := s[i]
		if inDouble {
			if c == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if c == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			if c == '\'' {
				inSingle = false
			}
			continue
		}
		switch c {
		case '"':
			inDouble = true
		case '\'':
			inSingle = true
		case '{':
			if i > 0 && s[i-1] == '$' {
				depth++
			}
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func evalBraceExpr(expr string, lookup Lookup, strict bool, depth int) (string, error) {
	if expr == "" {
		return "", fmt.Errorf("empty variable expression '${}'")
	}
	if !isIdentStart(expr[0]) {
		return "", fmt.Errorf("invalid variable name in ${%s}", expr)
	}
	j := 0
	for j < len(expr) && isIdentChar(expr[j]) {
		j++
	}
	name := expr[:j]
	rest := expr[j:]

	val, ok := lookup(name)
	if rest == "" {
		if !ok && strict {
			return "", fmt.Errorf("undefined environment variable %q", name)
		}
		return val, nil
	}

	switch {
	case strings.HasPrefix(rest, ":-"):
		if !ok || val == "" {
			return renderDepth(rest[2:], lookup, strict, depth+1)
		}
		return val, nil
	case strings.HasPrefix(rest, "-"):
		if !ok {
			return renderDepth(rest[1:], lookup, strict, depth+1)
		}
		return val, nil
	case strings.HasPrefix(rest, ":?"):
		if !ok || val == "" {
			msg := strings.TrimSpace(rest[2:])
			if msg == "" {
				msg = "parameter null or not set"
			}
			return "", fmt.Errorf("required variable %s: %s", name, msg)
		}
		return val, nil
	case strings.HasPrefix(rest, "?"):
		if !ok {
			msg := strings.TrimSpace(rest[1:])
			if msg == "" {
				msg = "parameter not set"
			}
			return "", fmt.Errorf("required variable %s: %s", name, msg)
		}
		return val, nil
	default:
		return "", fmt.Errorf("unsupported modifier in ${%s}", expr)
	}
}

func isIdentStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
}

func isIdentChar(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

// ParseEnvFile parses a .env file into a string map.
func ParseEnvFile(data []byte) (map[string]string, error) {
	raw, err := convert.Parse("env", data)
	if err != nil {
		return nil, err
	}
	m, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected .env structure")
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		if s, ok := v.(string); ok {
			out[k] = s
		} else {
			out[k] = fmt.Sprint(v)
		}
	}
	return out, nil
}

// EnvDiff summarizes differences between two .env maps (e.g. .env.example vs .env).
type EnvDiff struct {
	Missing []string        `json:"missing,omitempty"` // in left, missing in right
	Extra   []string        `json:"extra,omitempty"`   // in right, not in left
	Changed []ChangedEnvKey `json:"changed,omitempty"` // present in both with different values
}

// ChangedEnvKey records a key whose value differs between two .env files.
type ChangedEnvKey struct {
	Key string `json:"key"`
	Old string `json:"old,omitempty"`
	New string `json:"new,omitempty"`
}

// HasDiff reports whether any missing, extra, or changed keys exist.
func (d EnvDiff) HasDiff(keysOnly bool) bool {
	if len(d.Missing) > 0 || len(d.Extra) > 0 {
		return true
	}
	return !keysOnly && len(d.Changed) > 0
}

// Diff compares two .env key-value maps.
func Diff(left, right map[string]string) EnvDiff {
	var d EnvDiff
	for k, lv := range left {
		rv, ok := right[k]
		if !ok {
			d.Missing = append(d.Missing, k)
		} else if lv != rv {
			d.Changed = append(d.Changed, ChangedEnvKey{Key: k, Old: lv, New: rv})
		}
	}
	for k := range right {
		if _, ok := left[k]; !ok {
			d.Extra = append(d.Extra, k)
		}
	}
	slices.Sort(d.Missing)
	slices.Sort(d.Extra)
	slices.SortFunc(d.Changed, func(a, b ChangedEnvKey) int {
		return strings.Compare(a.Key, b.Key)
	})
	return d
}

// strongSensitiveTokens are always masked regardless of any allowlist.
var strongSensitiveTokens = []string{
	"SECRET", "TOKEN", "PASSWORD", "PASSWD", "PASS", "CREDENTIAL", "PRIVATE",
	"DSN", "COOKIE", "SIGNATURE", "JWT", "CONNECTION_STRING", "CONN_STR",
}

// isBenignOSKey matches a narrow allowlist of well-known non-secret OS
// variables that would otherwise trip weaker ambiguous tokens (AUTH, KEY, PWD).
func isBenignOSKey(upperKey string) bool {
	if upperKey == "PWD" || upperKey == "OLDPWD" || upperKey == "SSH_AUTH_SOCK" {
		return true
	}
	return strings.HasPrefix(upperKey, "KEYBOARD_LAYOUT")
}

// IsSensitiveKey reports whether an environment variable name looks like a
// secret or credential that should be masked by default.
func IsSensitiveKey(key string) bool {
	u := strings.ToUpper(key)
	for _, tok := range strongSensitiveTokens {
		if strings.Contains(u, tok) {
			return true
		}
	}
	if isBenignOSKey(u) {
		return false
	}
	if strings.Contains(u, "AUTH") || strings.Contains(u, "CERT") {
		return true
	}
	for _, seg := range strings.Split(u, "_") {
		if seg == "KEY" || seg == "KEYS" || seg == "APIKEY" || seg == "PWD" {
			return true
		}
	}
	return false
}

// MaskValue masks values whose key looks sensitive (fully replaced with "****"
// to avoid revealing length or characters), and redacts embedded credentials
// in URL values (e.g. DATABASE_URL=postgres://user:pass@host/db).
func MaskValue(key, val string) string {
	if val == "" {
		return ""
	}
	if IsSensitiveKey(key) {
		return "****"
	}
	if redacted, ok := redactURLCredentials(val); ok {
		return redacted
	}
	return val
}

// redactURLCredentials fails closed on URLs carrying userinfo credentials:
//   - Validates only the RFC 3986 scheme before "://", so malformed percent-
//     escapes in the path/query/fragment never bypass redaction.
//   - Uses the last '@' in the authority so unescaped '@' in passwords does
//     not leak the tail.
//   - Handles unescaped '/' inside credentials (e.g. postgres://user:pa/ss@host/db)
//     by also redacting when '@' appears after '/' with ':' preceding it.
func redactURLCredentials(val string) (string, bool) {
	schemeEnd := strings.Index(val, "://")
	if schemeEnd <= 0 || !isValidURLScheme(val[:schemeEnd]) {
		return "", false
	}
	rest := val[schemeEnd+3:]
	if !strings.Contains(rest, "@") {
		return "", false
	}

	// Normal case: '@' within authority (before '/', '?', '#').
	authEnd := strings.IndexAny(rest, "/?#")
	if authEnd < 0 {
		authEnd = len(rest)
	}
	if lastAt := strings.LastIndexByte(rest[:authEnd], '@'); lastAt > 0 {
		return val[:schemeEnd+3] + "****" + rest[lastAt:], true
	}

	// Fallback for unescaped '/' inside password before '@'
	// (e.g. postgres://user:pa/ss@host/db). If url.Parse succeeds with no
	// userinfo (e.g. https://example.com:8443/images/@2x.png or
	// https://example.com/path:tag/@user), leave the URL intact.
	if u, err := url.Parse(val); err == nil && u.User == nil {
		return "", false
	}
	beforeQF := rest
	if qf := strings.IndexAny(rest, "?#"); qf >= 0 {
		beforeQF = rest[:qf]
	}
	if lastAt := strings.LastIndexByte(beforeQF, '@'); lastAt > 0 && strings.Contains(beforeQF[:lastAt], ":") {
		return val[:schemeEnd+3] + "****" + rest[lastAt:], true
	}
	return "", false
}

func isValidURLScheme(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isAlpha {
				return false
			}
		} else if !isAlpha && !isDigit && c != '+' && c != '-' && c != '.' {
			return false
		}
	}
	return true
}
