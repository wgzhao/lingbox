// Package sdiff performs semantic (format- and key-order-independent) diffs
// between structured configuration files (JSON, YAML, TOML, INI, .env).
package sdiff

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/wgzhao/lingbox/internal/convert"
	"gopkg.in/yaml.v3"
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
// semantic differences between them. Multi-document YAML streams are diffed
// across all documents, and 64-bit integer precision is preserved.
func DiffData(formatA string, dataA []byte, formatB string, dataB []byte) ([]Change, error) {
	va, multiA, err := parseForDiff(formatA, dataA)
	if err != nil {
		return nil, fmt.Errorf("parse left (%s): %w", formatA, err)
	}
	vb, multiB, err := parseForDiff(formatB, dataB)
	if err != nil {
		return nil, fmt.Errorf("parse right (%s): %w", formatB, err)
	}
	if multiA || multiB {
		docsA := toDocSlice(va, multiA)
		docsB := toDocSlice(vb, multiB)
		var changes []Change
		maxDocs := max(len(docsA), len(docsB))
		for i := 0; i < maxDocs; i++ {
			prefix := fmt.Sprintf("doc[%d]", i)
			switch {
			case i >= len(docsA):
				changes = append(changes, Change{Path: prefix, Kind: KindAdded, New: docsB[i]})
			case i >= len(docsB):
				changes = append(changes, Change{Path: prefix, Kind: KindRemoved, Old: docsA[i]})
			default:
				diffNode(prefix, docsA[i], docsB[i], &changes)
			}
		}
		return changes, nil
	}
	return DiffValues(va, vb), nil
}

func toDocSlice(v any, isMulti bool) []any {
	if isMulti {
		return v.([]any)
	}
	return []any{v}
}

// parseForDiff preserves json.Number for JSON and decodes all documents for YAML.
func parseForDiff(format string, data []byte) (any, bool, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "json":
		var v any
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		if err := dec.Decode(&v); err != nil {
			return nil, false, fmt.Errorf("invalid JSON: %w", err)
		}
		// Reject trailing non-whitespace tokens.
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			return nil, false, fmt.Errorf("unexpected trailing content after JSON value")
		}
		return v, false, nil
	case "yaml", "yml":
		dec := yaml.NewDecoder(bytes.NewReader(data))
		var docs []any
		for {
			var doc any
			err := dec.Decode(&doc)
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return nil, false, fmt.Errorf("invalid YAML: %w", err)
			}
			docs = append(docs, normalizeYAML(doc))
		}
		if len(docs) == 0 {
			return nil, false, nil
		}
		if len(docs) == 1 {
			return docs[0], false, nil
		}
		return docs, true, nil
	default:
		v, err := convert.Parse(format, data)
		return v, false, err
	}
}

func normalizeYAML(v any) any {
	switch x := v.(type) {
	case map[any]any:
		m := make(map[string]any, len(x))
		for k, val := range x {
			m[fmt.Sprint(k)] = normalizeYAML(val)
		}
		return m
	case map[string]any:
		m := make(map[string]any, len(x))
		for k, val := range x {
			m[k] = normalizeYAML(val)
		}
		return m
	case []any:
		s := make([]any, len(x))
		for i, val := range x {
			s[i] = normalizeYAML(val)
		}
		return s
	default:
		return v
	}
}

// DiffValues computes the semantic differences between two normalized Go
// values (maps, slices, scalars).
func DiffValues(a, b any) []Change {
	var changes []Change
	diffNode("$", a, b, &changes)
	return changes
}

// ParseFormatFlag parses either a single format ("yaml") or a per-side
// "left:right" format pair ("json:yaml").
func ParseFormatFlag(flag string) (string, string, error) {
	s := strings.ToLower(strings.TrimSpace(flag))
	if s == "" {
		return "", "", nil
	}
	if left, right, ok := strings.Cut(s, ":"); ok {
		left = strings.TrimSpace(left)
		right = strings.TrimSpace(right)
		if left == "" || right == "" {
			return "", "", fmt.Errorf("invalid --format %q (expected format or left:right)", flag)
		}
		return left, right, nil
	}
	return s, s, nil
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
		return "", fmt.Errorf("cannot infer format from %q (pass --format json|yaml|toml|ini|env or left:right)", path)
	}
}

func diffNode(path string, a, b any, out *[]Change) {
	if valuesEqual(a, b) {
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

func valuesEqual(a, b any) bool {
	if ra, okA := toExactRat(a); okA {
		if rb, okB := toExactRat(b); okB {
			return ra.Cmp(rb) == 0
		}
		return false
	}
	if _, okB := toExactRat(b); okB {
		return false
	}
	return reflect.DeepEqual(a, b)
}

func toExactRat(v any) (*big.Rat, bool) {
	switch x := v.(type) {
	case int:
		return new(big.Rat).SetInt64(int64(x)), true
	case int64:
		return new(big.Rat).SetInt64(x), true
	case uint64:
		return new(big.Rat).SetInt(new(big.Int).SetUint64(x)), true
	case float64:
		r := new(big.Rat)
		if _, ok := r.SetString(strconv.FormatFloat(x, 'g', -1, 64)); ok {
			return r, true
		}
		return nil, false
	case json.Number:
		r := new(big.Rat)
		if _, ok := r.SetString(x.String()); ok {
			return r, true
		}
		return nil, false
	default:
		return nil, false
	}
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

func formatVal(v any) string {
	switch x := v.(type) {
	case json.Number:
		return x.String()
	case float64:
		if x == float64(int64(x)) {
			return fmt.Sprintf("%d", int64(x))
		}
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(raw)
}
