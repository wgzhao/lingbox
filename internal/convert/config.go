package convert

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// --- .env ---

func parseEnv(input []byte) (map[string]any, error) {
	out := make(map[string]any)
	sc := bufio.NewScanner(bytes.NewReader(input))
	lineNum := 0
	for sc.Scan() {
		lineNum++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "export "); ok {
			line = strings.TrimSpace(rest)
		}
		key, rawVal, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("invalid .env line %d: missing '='", lineNum)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return nil, fmt.Errorf("invalid .env line %d: empty key", lineNum)
		}
		val, err := parseEnvValue(strings.TrimSpace(rawVal))
		if err != nil {
			return nil, fmt.Errorf("invalid .env line %d: %w", lineNum, err)
		}
		out[key] = val
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func parseEnvValue(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	if s[0] == '\'' {
		end := strings.IndexByte(s[1:], '\'')
		if end < 0 {
			return "", fmt.Errorf("unterminated single-quoted value")
		}
		return s[1 : 1+end], nil
	}
	if s[0] == '"' {
		var b strings.Builder
		for i := 1; i < len(s); i++ {
			if s[i] == '\\' && i+1 < len(s) {
				i++
				switch s[i] {
				case 'n':
					b.WriteByte('\n')
				case 'r':
					b.WriteByte('\r')
				case 't':
					b.WriteByte('\t')
				case '"', '\\':
					b.WriteByte(s[i])
				default:
					b.WriteByte('\\')
					b.WriteByte(s[i])
				}
				continue
			}
			if s[i] == '"' {
				return b.String(), nil
			}
			b.WriteByte(s[i])
		}
		return "", fmt.Errorf("unterminated double-quoted value")
	}
	// Unquoted: strip trailing inline comment preceded by whitespace.
	for i := 0; i < len(s); i++ {
		if s[i] == '#' && i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
			return strings.TrimSpace(s[:i]), nil
		}
	}
	return s, nil
}

func renderEnv(data any) ([]byte, error) {
	m, ok := data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("cannot convert to env: top-level value must be an object")
	}
	flat := make(map[string]string)
	flattenEnv("", m, flat)
	keys := sortedKeys(flat)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%s=%s", k, formatEnvValue(flat[k]))
	}
	return []byte(b.String()), nil
}

func flattenEnv(prefix string, m map[string]any, dst map[string]string) {
	for k, v := range m {
		full := k
		if prefix != "" {
			full = prefix + "_" + k
		}
		switch sub := v.(type) {
		case map[string]any:
			flattenEnv(full, sub, dst)
		case nil:
			dst[full] = ""
		case string:
			dst[full] = sub
		case []any:
			raw, _ := json.Marshal(sub)
			dst[full] = string(raw)
		default:
			dst[full] = fmt.Sprint(sub)
		}
	}
}

func formatEnvValue(v string) string {
	if v == "" {
		return ""
	}
	needsQuote := strings.ContainsAny(v, " \t\n\r#\"'=$")
	if !needsQuote {
		return v
	}
	return strconv.Quote(v)
}

// --- INI ---

func parseINI(input []byte) (map[string]any, error) {
	root := make(map[string]any)
	var current map[string]any
	sc := bufio.NewScanner(bytes.NewReader(input))
	lineNum := 0
	for sc.Scan() {
		lineNum++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			end := strings.IndexByte(line, ']')
			if end < 0 {
				return nil, fmt.Errorf("invalid INI line %d: unclosed section header", lineNum)
			}
			secName := strings.TrimSpace(line[1:end])
			if secName == "" {
				return nil, fmt.Errorf("invalid INI line %d: empty section name", lineNum)
			}
			sec, ok := root[secName].(map[string]any)
			if !ok {
				sec = make(map[string]any)
				root[secName] = sec
			}
			current = sec
			continue
		}
		key, rawVal, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("invalid INI line %d: expected key = value", lineNum)
		}
		key = strings.TrimSpace(key)
		val := parseINIScalar(strings.TrimSpace(rawVal))
		if current != nil {
			current[key] = val
		} else {
			root[key] = val
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return root, nil
}

func parseINIScalar(s string) any {
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		if s[0] == '"' {
			if u, err := strconv.Unquote(s); err == nil {
				return u
			}
		}
		return s[1 : len(s)-1]
	}
	// Strip inline comment preceded by whitespace.
	for i := 0; i < len(s); i++ {
		if (s[i] == ';' || s[i] == '#') && i > 0 && (s[i-1] == ' ' || s[i-1] == '\t') {
			s = strings.TrimSpace(s[:i])
			break
		}
	}
	switch strings.ToLower(s) {
	case "true":
		return true
	case "false":
		return false
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f
	}
	return s
}

func renderINI(data any) ([]byte, error) {
	m, ok := data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("cannot convert to INI: top-level value must be an object")
	}
	var b strings.Builder
	writeINISection(&b, "", m)
	return []byte(strings.TrimRight(b.String(), "\n")), nil
}

func writeINISection(b *strings.Builder, section string, m map[string]any) {
	keys := sortedMapKeys(m)
	var scalars, tables []string
	for _, k := range keys {
		if _, isMap := m[k].(map[string]any); isMap {
			tables = append(tables, k)
		} else {
			scalars = append(scalars, k)
		}
	}
	if section != "" && (len(scalars) > 0 || len(tables) == 0) {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(b, "[%s]\n", section)
	}
	for _, k := range scalars {
		fmt.Fprintf(b, "%s = %s\n", k, formatINIValue(m[k]))
	}
	for _, k := range tables {
		sub := m[k].(map[string]any)
		subName := k
		if section != "" {
			subName = section + "." + k
		}
		writeINISection(b, subName, sub)
	}
}

func formatINIValue(v any) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		if strings.ContainsAny(val, "\n\r;#") || strings.HasPrefix(val, " ") || strings.HasSuffix(val, " ") {
			return strconv.Quote(val)
		}
		return val
	case []any:
		raw, _ := json.Marshal(val)
		return string(raw)
	default:
		return fmt.Sprint(val)
	}
}

// --- TOML ---

func parseTOML(input []byte) (map[string]any, error) {
	root := make(map[string]any)
	cur := root

	lines := splitLogicalTOMLLines(string(input))
	for _, entry := range lines {
		line := strings.TrimSpace(entry.text)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[[") && strings.HasSuffix(line, "]]") {
			path, err := splitTOMLKeyPath(strings.TrimSpace(line[2 : len(line)-2]))
			if err != nil {
				return nil, fmt.Errorf("TOML line %d: %w", entry.line, err)
			}
			tbl, err := ensureTOMLArrayTable(root, path)
			if err != nil {
				return nil, fmt.Errorf("TOML line %d: %w", entry.line, err)
			}
			cur = tbl
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			path, err := splitTOMLKeyPath(strings.TrimSpace(line[1 : len(line)-1]))
			if err != nil {
				return nil, fmt.Errorf("TOML line %d: %w", entry.line, err)
			}
			tbl, err := ensureTOMLTable(root, path)
			if err != nil {
				return nil, fmt.Errorf("TOML line %d: %w", entry.line, err)
			}
			cur = tbl
			continue
		}

		eqIdx := findTOMLKeySep(line)
		if eqIdx < 0 {
			return nil, fmt.Errorf("TOML line %d: expected key = value", entry.line)
		}
		keyPath, err := splitTOMLKeyPath(strings.TrimSpace(line[:eqIdx]))
		if err != nil {
			return nil, fmt.Errorf("TOML line %d: %w", entry.line, err)
		}
		val, err := parseTOMLValue(strings.TrimSpace(line[eqIdx+1:]))
		if err != nil {
			return nil, fmt.Errorf("TOML line %d: %w", entry.line, err)
		}
		target := cur
		if len(keyPath) > 1 {
			target, err = ensureTOMLTable(cur, keyPath[:len(keyPath)-1])
			if err != nil {
				return nil, fmt.Errorf("TOML line %d: %w", entry.line, err)
			}
		}
		target[keyPath[len(keyPath)-1]] = val
	}
	return root, nil
}

type logicalLine struct {
	line int
	text string
}

// splitLogicalTOMLLines strips comments outside strings and joins multiline
// arrays and multiline strings into logical statements.
func splitLogicalTOMLLines(src string) []logicalLine {
	rawLines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out []logicalLine
	var buf strings.Builder
	startLine := 0
	bracketDepth := 0
	braceDepth := 0
	inTriple := ""

	for idx, raw := range rawLines {
		lineNum := idx + 1
		if inTriple != "" {
			buf.WriteByte('\n')
			if end := strings.Index(raw, inTriple); end >= 0 {
				buf.WriteString(raw[:end+3])
				rest := stripTOMLComment(raw[end+3:])
				buf.WriteString(rest)
				inTriple = ""
				if bracketDepth == 0 && braceDepth == 0 {
					out = append(out, logicalLine{line: startLine, text: buf.String()})
					buf.Reset()
				}
			} else {
				buf.WriteString(raw)
			}
			continue
		}

		cleaned := stripTOMLComment(raw)
		trimmed := strings.TrimSpace(cleaned)
		if buf.Len() == 0 {
			if trimmed == "" {
				continue
			}
			startLine = lineNum
		} else {
			buf.WriteByte(' ')
		}
		buf.WriteString(trimmed)

		// Track multiline triple quotes and bracket/brace balance.
		s := trimmed
		inSingle, inDouble := false, false
		for i := 0; i < len(s); i++ {
			if !inSingle && !inDouble {
				if strings.HasPrefix(s[i:], `"""`) {
					if end := strings.Index(s[i+3:], `"""`); end >= 0 {
						i += 3 + end + 2
						continue
					}
					inTriple = `"""`
					break
				}
				if strings.HasPrefix(s[i:], `'''`) {
					if end := strings.Index(s[i+3:], `'''`); end >= 0 {
						i += 3 + end + 2
						continue
					}
					inTriple = `'''`
					break
				}
			}
			c := s[i]
			if inDouble {
				if c == '\\' {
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
			case '[':
				bracketDepth++
			case ']':
				if bracketDepth > 0 {
					bracketDepth--
				}
			case '{':
				braceDepth++
			case '}':
				if braceDepth > 0 {
					braceDepth--
				}
			}
		}

		if inTriple == "" && bracketDepth == 0 && braceDepth == 0 {
			out = append(out, logicalLine{line: startLine, text: buf.String()})
			buf.Reset()
		}
	}
	if buf.Len() > 0 {
		out = append(out, logicalLine{line: startLine, text: buf.String()})
	}
	return out
}

func stripTOMLComment(line string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inDouble {
			if c == '\\' {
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
		case '#':
			return line[:i]
		}
	}
	return line
}

func findTOMLKeySep(line string) int {
	inSingle, inDouble := false, false
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inDouble {
			if c == '\\' {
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
		case '=':
			return i
		}
	}
	return -1
}

func splitTOMLKeyPath(raw string) ([]string, error) {
	if raw == "" {
		return nil, fmt.Errorf("empty key")
	}
	var parts []string
	var cur strings.Builder
	inSingle, inDouble := false, false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if inDouble {
			if c == '\\' && i+1 < len(raw) {
				i++
				cur.WriteByte(raw[i])
				continue
			}
			if c == '"' {
				inDouble = false
				continue
			}
			cur.WriteByte(c)
			continue
		}
		if inSingle {
			if c == '\'' {
				inSingle = false
				continue
			}
			cur.WriteByte(c)
			continue
		}
		switch c {
		case '"':
			inDouble = true
		case '\'':
			inSingle = true
		case '.':
			k := strings.TrimSpace(cur.String())
			if k == "" {
				return nil, fmt.Errorf("empty key segment in %q", raw)
			}
			parts = append(parts, k)
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	if inSingle || inDouble {
		return nil, fmt.Errorf("unterminated quoted key in %q", raw)
	}
	k := strings.TrimSpace(cur.String())
	if k == "" {
		return nil, fmt.Errorf("empty key segment in %q", raw)
	}
	parts = append(parts, k)
	return parts, nil
}

func ensureTOMLTable(root map[string]any, path []string) (map[string]any, error) {
	cur := root
	for _, seg := range path {
		existing, ok := cur[seg]
		if !ok {
			next := make(map[string]any)
			cur[seg] = next
			cur = next
			continue
		}
		switch v := existing.(type) {
		case map[string]any:
			cur = v
		case []any:
			if len(v) == 0 {
				return nil, fmt.Errorf("empty array table %q", seg)
			}
			last, ok := v[len(v)-1].(map[string]any)
			if !ok {
				return nil, fmt.Errorf("key %q is not a table", seg)
			}
			cur = last
		default:
			return nil, fmt.Errorf("key %q is already defined as a scalar", seg)
		}
	}
	return cur, nil
}

func ensureTOMLArrayTable(root map[string]any, path []string) (map[string]any, error) {
	parent := root
	if len(path) > 1 {
		var err error
		parent, err = ensureTOMLTable(root, path[:len(path)-1])
		if err != nil {
			return nil, err
		}
	}
	lastKey := path[len(path)-1]
	item := make(map[string]any)
	existing, ok := parent[lastKey]
	if !ok {
		parent[lastKey] = []any{item}
		return item, nil
	}
	arr, ok := existing.([]any)
	if !ok {
		return nil, fmt.Errorf("key %q is not an array of tables", lastKey)
	}
	parent[lastKey] = append(arr, item)
	return item, nil
}

func parseTOMLValue(s string) (any, error) {
	if s == "" {
		return nil, fmt.Errorf("empty value")
	}
	if strings.HasPrefix(s, `"""`) && strings.HasSuffix(s, `"""`) && len(s) >= 6 {
		body := strings.TrimPrefix(s[3:len(s)-3], "\n")
		return body, nil
	}
	if strings.HasPrefix(s, `'''`) && strings.HasSuffix(s, `'''`) && len(s) >= 6 {
		body := strings.TrimPrefix(s[3:len(s)-3], "\n")
		return body, nil
	}
	if s[0] == '"' {
		u, err := strconv.Unquote(s)
		if err != nil {
			return nil, fmt.Errorf("invalid string %s: %w", s, err)
		}
		return u, nil
	}
	if s[0] == '\'' {
		if len(s) < 2 || s[len(s)-1] != '\'' {
			return nil, fmt.Errorf("unterminated literal string %s", s)
		}
		return s[1 : len(s)-1], nil
	}
	if s[0] == '[' {
		if s[len(s)-1] != ']' {
			return nil, fmt.Errorf("unclosed array %s", s)
		}
		inner := strings.TrimSpace(s[1 : len(s)-1])
		if inner == "" {
			return []any{}, nil
		}
		items, err := splitTOMLList(inner)
		if err != nil {
			return nil, err
		}
		out := make([]any, 0, len(items))
		for _, it := range items {
			v, err := parseTOMLValue(it)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	if s[0] == '{' {
		if s[len(s)-1] != '}' {
			return nil, fmt.Errorf("unclosed inline table %s", s)
		}
		inner := strings.TrimSpace(s[1 : len(s)-1])
		m := make(map[string]any)
		if inner == "" {
			return m, nil
		}
		items, err := splitTOMLList(inner)
		if err != nil {
			return nil, err
		}
		for _, it := range items {
			eq := findTOMLKeySep(it)
			if eq < 0 {
				return nil, fmt.Errorf("invalid inline table entry %q", it)
			}
			kp, err := splitTOMLKeyPath(strings.TrimSpace(it[:eq]))
			if err != nil {
				return nil, err
			}
			v, err := parseTOMLValue(strings.TrimSpace(it[eq+1:]))
			if err != nil {
				return nil, err
			}
			tgt := m
			if len(kp) > 1 {
				tgt, err = ensureTOMLTable(m, kp[:len(kp)-1])
				if err != nil {
					return nil, err
				}
			}
			tgt[kp[len(kp)-1]] = v
		}
		return m, nil
	}
	if s == "true" {
		return true, nil
	}
	if s == "false" {
		return false, nil
	}
	numStr := strings.ReplaceAll(s, "_", "")
	if n, err := strconv.ParseInt(numStr, 0, 64); err == nil {
		return n, nil
	}
	if f, err := strconv.ParseFloat(numStr, 64); err == nil {
		return f, nil
	}
	// Preserve ISO/RFC3339 datetimes as strings.
	return s, nil
}

func splitTOMLList(s string) ([]string, error) {
	var parts []string
	var cur strings.Builder
	depth := 0
	inSingle, inDouble := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inDouble {
			cur.WriteByte(c)
			if c == '\\' && i+1 < len(s) {
				i++
				cur.WriteByte(s[i])
				continue
			}
			if c == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			cur.WriteByte(c)
			if c == '\'' {
				inSingle = false
			}
			continue
		}
		switch c {
		case '"':
			inDouble = true
			cur.WriteByte(c)
		case '\'':
			inSingle = true
			cur.WriteByte(c)
		case '[', '{':
			depth++
			cur.WriteByte(c)
		case ']', '}':
			depth--
			cur.WriteByte(c)
		case ',':
			if depth == 0 {
				p := strings.TrimSpace(cur.String())
				if p != "" {
					parts = append(parts, p)
				}
				cur.Reset()
				continue
			}
			cur.WriteByte(c)
		default:
			cur.WriteByte(c)
		}
	}
	if p := strings.TrimSpace(cur.String()); p != "" {
		parts = append(parts, p)
	}
	return parts, nil
}

func renderTOML(data any) ([]byte, error) {
	m, ok := data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("cannot convert to TOML: top-level value must be an object")
	}
	var b strings.Builder
	writeTOMLTable(&b, nil, m)
	return []byte(strings.TrimRight(b.String(), "\n")), nil
}

func writeTOMLTable(b *strings.Builder, prefix []string, m map[string]any) {
	keys := sortedMapKeys(m)
	var scalars, subTables, arrTables []string
	for _, k := range keys {
		switch v := m[k].(type) {
		case map[string]any:
			subTables = append(subTables, k)
		case []any:
			if isArrayOfMaps(v) {
				arrTables = append(arrTables, k)
			} else {
				scalars = append(scalars, k)
			}
		default:
			scalars = append(scalars, k)
		}
	}

	if len(prefix) > 0 && (len(scalars) > 0 || (len(subTables) == 0 && len(arrTables) == 0)) {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(b, "[%s]\n", formatTOMLPath(prefix))
	}
	for _, k := range scalars {
		if m[k] == nil {
			continue // TOML has no null type
		}
		fmt.Fprintf(b, "%s = %s\n", formatTOMLKey(k), formatTOMLValue(m[k]))
	}
	for _, k := range subTables {
		next := append(slices.Clone(prefix), k)
		writeTOMLTable(b, next, m[k].(map[string]any))
	}
	for _, k := range arrTables {
		next := append(slices.Clone(prefix), k)
		for _, item := range m[k].([]any) {
			if b.Len() > 0 {
				b.WriteByte('\n')
			}
			fmt.Fprintf(b, "[[%s]]\n", formatTOMLPath(next))
			writeTOMLTableBody(b, next, item.(map[string]any))
		}
	}
}

func writeTOMLTableBody(b *strings.Builder, prefix []string, m map[string]any) {
	keys := sortedMapKeys(m)
	var scalars, subTables, arrTables []string
	for _, k := range keys {
		switch v := m[k].(type) {
		case map[string]any:
			subTables = append(subTables, k)
		case []any:
			if isArrayOfMaps(v) {
				arrTables = append(arrTables, k)
			} else {
				scalars = append(scalars, k)
			}
		default:
			scalars = append(scalars, k)
		}
	}
	for _, k := range scalars {
		if m[k] == nil {
			continue
		}
		fmt.Fprintf(b, "%s = %s\n", formatTOMLKey(k), formatTOMLValue(m[k]))
	}
	for _, k := range subTables {
		next := append(slices.Clone(prefix), k)
		writeTOMLTable(b, next, m[k].(map[string]any))
	}
	for _, k := range arrTables {
		next := append(slices.Clone(prefix), k)
		for _, item := range m[k].([]any) {
			if b.Len() > 0 {
				b.WriteByte('\n')
			}
			fmt.Fprintf(b, "[[%s]]\n", formatTOMLPath(next))
			writeTOMLTableBody(b, next, item.(map[string]any))
		}
	}
}

func isArrayOfMaps(arr []any) bool {
	if len(arr) == 0 {
		return false
	}
	for _, el := range arr {
		if _, ok := el.(map[string]any); !ok {
			return false
		}
	}
	return true
}

func formatTOMLPath(parts []string) string {
	out := make([]string, len(parts))
	for i, p := range parts {
		out[i] = formatTOMLKey(p)
	}
	return strings.Join(out, ".")
}

func formatTOMLKey(k string) string {
	if k == "" {
		return `""`
	}
	for i := 0; i < len(k); i++ {
		c := k[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-'
		if !ok {
			return strconv.Quote(k)
		}
	}
	return k
}

func formatTOMLValue(v any) string {
	switch val := v.(type) {
	case string:
		return strconv.Quote(val)
	case bool:
		return strconv.FormatBool(val)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		if val == float64(int64(val)) {
			return strconv.FormatInt(int64(val), 10)
		}
		return strconv.FormatFloat(val, 'f', -1, 64)
	case []any:
		elems := make([]string, len(val))
		for i, el := range val {
			elems[i] = formatTOMLValue(el)
		}
		return "[" + strings.Join(elems, ", ") + "]"
	case map[string]any:
		keys := sortedMapKeys(val)
		pairs := make([]string, 0, len(keys))
		for _, k := range keys {
			pairs = append(pairs, fmt.Sprintf("%s = %s", formatTOMLKey(k), formatTOMLValue(val[k])))
		}
		return "{ " + strings.Join(pairs, ", ") + " }"
	default:
		return strconv.Quote(fmt.Sprint(val))
	}
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func sortedMapKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
