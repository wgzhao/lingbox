package jsonx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type pathStep struct {
	key      string
	isIndex  bool
	index    int
	wildcard bool
}

// Get evaluates a lightweight dot/bracket path against JSON input and returns
// the matched value. Supported forms:
//   - "." or ""              -> root value
//   - ".a.b" / "a.b"         -> object field traversal
//   - ".items[0].name"       -> array indexing (negative indices count from end)
//   - ".items[].name" / "[*]" -> wildcard projection across array elements
//   - `.["key.with.dots"]`   -> quoted object keys
func Get(input []byte, expr string) (any, error) {
	if !json.Valid(input) {
		return nil, fmt.Errorf("invalid JSON: %s", syntaxError(input))
	}
	var root any
	dec := json.NewDecoder(bytes.NewReader(input))
	dec.UseNumber()
	if err := dec.Decode(&root); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	steps, err := parsePath(expr)
	if err != nil {
		return nil, err
	}
	return evalSteps(root, steps)
}

// FormatValue formats a value extracted by Get. When raw is true, string values
// are returned without JSON quotes.
func FormatValue(v any, raw, compact bool) ([]byte, error) {
	if raw {
		switch s := v.(type) {
		case string:
			return []byte(s), nil
		case json.Number:
			return []byte(s.String()), nil
		case bool:
			return []byte(strconv.FormatBool(s)), nil
		case nil:
			return []byte("null"), nil
		}
	}
	if compact {
		return json.Marshal(v)
	}
	return json.MarshalIndent(v, "", "  ")
}

func parsePath(expr string) ([]pathStep, error) {
	s := strings.TrimSpace(expr)
	if s == "" || s == "." {
		return nil, nil
	}
	s = strings.TrimPrefix(s, "$")
	var steps []pathStep
	i := 0
	for i < len(s) {
		switch s[i] {
		case '.':
			i++
			if i >= len(s) {
				return nil, fmt.Errorf("trailing '.' in path %q", expr)
			}
			if s[i] == '[' {
				continue
			}
			start := i
			for i < len(s) && s[i] != '.' && s[i] != '[' {
				i++
			}
			key := s[start:i]
			if key == "" {
				return nil, fmt.Errorf("empty key in path %q", expr)
			}
			steps = append(steps, pathStep{key: key})
		case '[':
			i++
			if i >= len(s) {
				return nil, fmt.Errorf("unclosed '[' in path %q", expr)
			}
			if s[i] == ']' {
				i++
				steps = append(steps, pathStep{wildcard: true})
				continue
			}
			if s[i] == '*' {
				if i+1 >= len(s) || s[i+1] != ']' {
					return nil, fmt.Errorf("expected ']' after '*' in path %q", expr)
				}
				i += 2
				steps = append(steps, pathStep{wildcard: true})
				continue
			}
			if s[i] == '"' || s[i] == '\'' {
				quote := s[i]
				i++
				var kb strings.Builder
				closed := false
				for i < len(s) {
					if s[i] == '\\' && i+1 < len(s) {
						i++
						kb.WriteByte(s[i])
						i++
						continue
					}
					if s[i] == quote {
						i++
						closed = true
						break
					}
					kb.WriteByte(s[i])
					i++
				}
				if !closed || i >= len(s) || s[i] != ']' {
					return nil, fmt.Errorf("unterminated quoted key in path %q", expr)
				}
				i++
				steps = append(steps, pathStep{key: kb.String()})
				continue
			}
			start := i
			for i < len(s) && s[i] != ']' {
				i++
			}
			if i >= len(s) {
				return nil, fmt.Errorf("unclosed '[' in path %q", expr)
			}
			idxStr := strings.TrimSpace(s[start:i])
			i++ // consume ']'
			idx, err := strconv.Atoi(idxStr)
			if err != nil {
				return nil, fmt.Errorf("invalid array index %q in path %q", idxStr, expr)
			}
			steps = append(steps, pathStep{isIndex: true, index: idx})
		default:
			start := i
			for i < len(s) && s[i] != '.' && s[i] != '[' {
				i++
			}
			steps = append(steps, pathStep{key: s[start:i]})
		}
	}
	return steps, nil
}

func evalSteps(cur any, steps []pathStep) (any, error) {
	if len(steps) == 0 {
		return cur, nil
	}
	step := steps[0]
	rest := steps[1:]

	switch {
	case step.wildcard:
		arr, ok := cur.([]any)
		if !ok {
			return nil, fmt.Errorf("cannot iterate non-array value (%T)", cur)
		}
		out := make([]any, 0, len(arr))
		for idx, el := range arr {
			v, err := evalSteps(el, rest)
			if err != nil {
				return nil, fmt.Errorf("element [%d]: %w", idx, err)
			}
			out = append(out, v)
		}
		return out, nil

	case step.isIndex:
		arr, ok := cur.([]any)
		if !ok {
			return nil, fmt.Errorf("cannot index non-array value with [%d]", step.index)
		}
		idx := step.index
		if idx < 0 {
			idx = len(arr) + idx
		}
		if idx < 0 || idx >= len(arr) {
			return nil, fmt.Errorf("array index %d out of range (len %d)", step.index, len(arr))
		}
		return evalSteps(arr[idx], rest)

	default:
		obj, ok := cur.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("cannot access key %q on non-object value", step.key)
		}
		val, exists := obj[step.key]
		if !exists {
			return nil, fmt.Errorf("key %q not found", step.key)
		}
		return evalSteps(val, rest)
	}
}
