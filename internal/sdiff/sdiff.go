// Package sdiff performs semantic (format- and key-order-independent) diffs
// between structured configuration files (JSON, YAML, TOML, INI, .env).
package sdiff

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/wgzhao/lingbox/internal/convert"
)

const (
	ansiReset  = "\x1b[0m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
)

// Kind describes a single structural difference.
type Kind string

const (
	KindAdded   Kind = "added"
	KindRemoved Kind = "removed"
	KindChanged Kind = "changed"
)

// Change records one added, removed, or modified leaf/node path.
type Change struct {
	Path string `json:"path"`
	Kind Kind   `json:"kind"`
	Old  any    `json:"old,omitempty"`
	New  any    `json:"new,omitempty"`
}

// DiffData parses two byte slices according to their formats and computes all
// semantic differences between them.
func DiffData(formatA string, dataA []byte, formatB string, dataB []byte) ([]Change, error) {
	va, err := convert.Parse(formatA, dataA)
	if err != nil {
		return nil, fmt.Errorf("parse left (%s): %w", formatA, err)
	}
	vb, err := convert.Parse(formatB, dataB)
	if err != nil {
		return nil, fmt.Errorf("parse right (%s): %w", formatB, err)
	}
	return DiffValues(va, vb), nil
}

// DiffValues computes the semantic differences between two normalized Go
// values (maps, slices, scalars).
func DiffValues(a, b any) []Change {
	var changes []Change
	diffNode("$", normalizeNumbers(a), normalizeNumbers(b), &changes)
	return changes
}

// FormatFromPath infers a config format from a file path.
func FormatFromPath(path string) (string, error) {
	base := strings.ToLower(filepath.Base(path))
	if base == ".env" || strings.HasPrefix(base, ".env.") {
		return "env", nil
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".json":
		return "json", nil
	case ".yaml", ".yml":
		return "yaml", nil
	case ".toml":
		return "toml", nil
	case ".ini", ".cfg", ".conf":
		return "ini", nil
	case ".env":
		return "env", nil
	default:
		return "", fmt.Errorf("cannot infer format from %q (pass --format json|yaml|toml|ini|env)", path)
	}
}

func diffNode(path string, a, b any, out *[]Change) {
	if reflect.DeepEqual(a, b) {
		return
	}

	ma, okA := a.(map[string]any)
	mb, okB := b.(map[string]any)
	if okA && okB {
		keys := unionMapKeys(ma, mb)
		for _, k := range keys {
			childPath := joinKey(path, k)
			va, hasA := ma[k]
			vb, hasB := mb[k]
			switch {
			case hasA && !hasB:
				*out = append(*out, Change{Path: childPath, Kind: KindRemoved, Old: va})
			case !hasA && hasB:
				*out = append(*out, Change{Path: childPath, Kind: KindAdded, New: vb})
			default:
				diffNode(childPath, va, vb, out)
			}
		}
		return
	}

	sa, okSA := a.([]any)
	sb, okSB := b.([]any)
	if okSA && okSB {
		maxLen := max(len(sa), len(sb))
		for i := 0; i < maxLen; i++ {
			childPath := fmt.Sprintf("%s[%d]", path, i)
			switch {
			case i >= len(sa):
				*out = append(*out, Change{Path: childPath, Kind: KindAdded, New: sb[i]})
			case i >= len(sb):
				*out = append(*out, Change{Path: childPath, Kind: KindRemoved, Old: sa[i]})
			default:
				diffNode(childPath, sa[i], sb[i], out)
			}
		}
		return
	}

	*out = append(*out, Change{Path: path, Kind: KindChanged, Old: a, New: b})
}

// Render formats a slice of changes into a readable diff output.
func Render(changes []Change, color bool) string {
	if len(changes) == 0 {
		return "no differences"
	}
	wrap := func(s, code string) string {
		if !color || code == "" {
			return s
		}
		return code + s + ansiReset
	}

	var added, removed, changed int
	var b strings.Builder
	for _, c := range changes {
		switch c.Kind {
		case KindAdded:
			added++
			fmt.Fprintln(&b, wrap(fmt.Sprintf("+ %s = %s", c.Path, formatVal(c.New)), ansiGreen))
		case KindRemoved:
			removed++
			fmt.Fprintln(&b, wrap(fmt.Sprintf("- %s = %s", c.Path, formatVal(c.Old)), ansiRed))
		case KindChanged:
			changed++
			fmt.Fprintln(&b, wrap(fmt.Sprintf("~ %s: %s -> %s", c.Path, formatVal(c.Old), formatVal(c.New)), ansiYellow))
		}
	}
	fmt.Fprintf(&b, "\nSummary: %d added, %d removed, %d changed", added, removed, changed)
	return b.String()
}

func joinKey(parent, key string) string {
	if strings.ContainsAny(key, ". \t[]\"") {
		return fmt.Sprintf("%s[%q]", parent, key)
	}
	if parent == "$" {
		return "." + key
	}
	return parent + "." + key
}

func unionMapKeys(a, b map[string]any) []string {
	seen := make(map[string]bool, len(a)+len(b))
	keys := make([]string, 0, len(a)+len(b))
	for k := range a {
		seen[k] = true
		keys = append(keys, k)
	}
	for k := range b {
		if !seen[k] {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	return keys
}

// normalizeNumbers converts int/int64/float64 to float64 so that JSON (float64)
// and YAML/TOML/INI (int/int64) compare equal when numerically identical.
func normalizeNumbers(v any) any {
	switch x := v.(type) {
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case uint64:
		return float64(x)
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, val := range x {
			m[k] = normalizeNumbers(val)
		}
		return m
	case []any:
		s := make([]any, len(x))
		for i, val := range x {
			s[i] = normalizeNumbers(val)
		}
		return s
	default:
		return v
	}
}

func formatVal(v any) string {
	if f, ok := v.(float64); ok && f == float64(int64(f)) {
		return fmt.Sprintf("%d", int64(f))
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(raw)
}
