// Package envtmpl provides enhanced envsubst-style template rendering
// (${VAR:-default}, ${VAR:?error}, --strict), .env file diffing, and
// secret-masked environment inspection.
package envtmpl

import (
	"fmt"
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
//   - ${VAR:-def}     def if VAR is unset or empty
//   - ${VAR-def}      def if VAR is unset
//   - ${VAR:?msg}     error with msg if VAR is unset or empty
//   - ${VAR?msg}      error with msg if VAR is unset
func Render(tmpl string, lookup Lookup, strict bool) (string, error) {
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
			val, err := evalBraceExpr(expr, lookup, strict)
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

func findClosingBrace(s string, start int) int {
	depth := 1
	for i := start; i < len(s); i++ {
		if s[i] == '{' && i > 0 && s[i-1] == '$' {
			depth++
			continue
		}
		if s[i] == '}' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func evalBraceExpr(expr string, lookup Lookup, strict bool) (string, error) {
	if expr == "" {
		return "", fmt.Errorf("empty variable expression '${}'")
	}
	// Find end of variable identifier.
	j := 0
	if !isIdentStart(expr[0]) {
		return "", fmt.Errorf("invalid variable name in ${%s}", expr)
	}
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
			return rest[2:], nil
		}
		return val, nil
	case strings.HasPrefix(rest, "-"):
		if !ok {
			return rest[1:], nil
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

var sensitiveTokens = []string{
	"SECRET", "TOKEN", "PASS", "PASSWORD", "KEY", "CREDENTIAL",
	"AUTH", "PRIVATE", "DSN", "COOKIE", "CERT", "SIGNATURE", "JWT",
}

// IsSensitiveKey reports whether an environment variable name looks like a
// secret or credential that should be masked by default.
func IsSensitiveKey(key string) bool {
	u := strings.ToUpper(key)
	for _, tok := range sensitiveTokens {
		if strings.Contains(u, tok) {
			return true
		}
	}
	return false
}

// MaskValue masks a value if its key looks sensitive.
func MaskValue(key, val string) string {
	if !IsSensitiveKey(key) || val == "" {
		return val
	}
	if len(val) <= 6 {
		return "****"
	}
	return val[:2] + "****" + val[len(val)-2:]
}
