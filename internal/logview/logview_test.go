package logview

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestParseAndFilter(t *testing.T) {
	input := strings.Join([]string{
		`{"time":"2026-12-23T10:00:01Z","level":"info","msg":"started","port":8080,"status":200}`,
		`{"time":"2026-12-23T10:00:02Z","severity":"error","msg":"db timeout","service":"orders","status":500}`,
		`ts=2026-12-23T10:00:03Z level=warn msg="slow query" service=orders duration=420ms`,
		`user=alice action=login`,
	}, "\n")

	var out bytes.Buffer
	f, err := ParseFieldFilter("service=orders")
	if err != nil {
		t.Fatalf("ParseFieldFilter: %v", err)
	}
	stats, err := Process(strings.NewReader(input), &out, Options{
		MinLevel: LevelWarn,
		Fields:   []FieldFilter{f},
		Color:    false,
	})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if stats.TotalLines != 4 || stats.MatchedLines != 2 || stats.PlainLines != 1 {
		t.Fatalf("unexpected counts (plain line must not be parsed as logfmt): %+v", stats)
	}
	if stats.Levels["ERROR"] != 1 || stats.Levels["WARN"] != 1 {
		t.Errorf("unexpected levels: %+v", stats.Levels)
	}
	if stats.StatusCodes["500"] != 1 {
		t.Errorf("expected status 500 count=1, got %+v", stats.StatusCodes)
	}
	if !strings.Contains(out.String(), "db timeout") || !strings.Contains(out.String(), "slow query") {
		t.Errorf("unexpected output:\n%s", out.String())
	}
}

func TestSeverityAliasAndNumericLevelAndDuplicateKeys(t *testing.T) {
	// -f severity=error must match JSON {"severity":"error"}.
	f, _ := ParseFieldFilter("severity=error")
	var out bytes.Buffer
	stats, err := Process(strings.NewReader(`{"severity":"error","msg":"boom"}`+"\n"), &out, Options{Fields: []FieldFilter{f}})
	if err != nil || stats.MatchedLines != 1 {
		t.Fatalf("severity filter failed: err=%v stats=%+v", err, stats)
	}

	// Numeric Pino level (50 -> ERROR).
	e := ParseLine(`{"level":50,"msg":"pino err"}`)
	if !e.HasLvl || e.Level != LevelError {
		t.Fatalf("numeric level 50 = %v (has=%v), want ERROR", e.Level, e.HasLvl)
	}

	// Duplicate keys in logfmt should only appear once in Keys.
	dup := ParseLine(`level=info msg="hello\nworld" k=1 k=2`)
	if len(dup.Keys) != 1 || dup.Fields["k"] != "2" {
		t.Fatalf("duplicate keys not deduped: keys=%v fields=%v", dup.Keys, dup.Fields)
	}
	if dup.Message != "hello\nworld" {
		t.Fatalf("escaped newline not decoded: %q", dup.Message)
	}
}

func TestNumericTimestampsAndEscapeSanitization(t *testing.T) {
	ref := time.Date(2026, 6, 15, 12, 34, 56, 789000000, time.UTC)
	want := ref.Local().Format("15:04:05.000")

	for _, raw := range []string{
		"1781526896789",       // ms
		"1781526896789000",    // us
		"1781526896789000000", // ns
	} {
		if got := formatTimestamp(raw); got != want {
			t.Errorf("formatTimestamp(%s) = %q, want %q", raw, got, want)
		}
	}

	// ANSI/OSC escape injection AND Unicode bidi (U+202E) must be sanitized.
	evil := ParseLine(`{"level":"info","msg":"ok\u001b]52;c;ZWF2aWw=\u0007"}`)
	rendered := FormatEntry(evil, false)
	if strings.Contains(rendered, "\x1b") || strings.Contains(rendered, "\x07") {
		t.Fatalf("unsanitized control chars in output: %q", rendered)
	}
	bidi := ParseLine("plain \u202e spoofed \u200b")
	bidiOut := FormatEntry(bidi, false)
	if strings.ContainsRune(bidiOut, '\u202e') || strings.ContainsRune(bidiOut, '\u200b') {
		t.Fatalf("unsanitized bidi/Cf rune in output: %q", bidiOut)
	}
	if !strings.Contains(bidiOut, `\u202e`) {
		t.Fatalf("expected escaped \\u202e in output: %q", bidiOut)
	}

	// Custom-key-only (including single-pair) logfmt works with explicit Format="logfmt".
	f, _ := ParseFieldFilter("service=orders")
	var out bytes.Buffer
	stats, err := Process(strings.NewReader("service=orders latency=420ms\nservice=orders\n"), &out, Options{
		Format: "logfmt",
		Fields: []FieldFilter{f},
	})
	if err != nil || stats.ParsedLogfmt != 2 || stats.MatchedLines != 2 {
		t.Fatalf("explicit logfmt failed: err=%v stats=%+v", err, stats)
	}
}

func TestNegatedFieldFilter(t *testing.T) {
	input := "level=info msg=ok env=prod\nlevel=info msg=ok env=dev\n"
	f, err := ParseFieldFilter("env!=dev")
	if err != nil {
		t.Fatalf("ParseFieldFilter: %v", err)
	}
	var out bytes.Buffer
	stats, err := Process(strings.NewReader(input), &out, Options{Fields: []FieldFilter{f}})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if stats.MatchedLines != 1 || !strings.Contains(out.String(), "env=prod") {
		t.Fatalf("unexpected negated filter output: matched=%d out=%q", stats.MatchedLines, out.String())
	}
}
