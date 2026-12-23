package logview

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseAndFilter(t *testing.T) {
	input := strings.Join([]string{
		`{"time":"2026-12-23T10:00:01Z","level":"info","msg":"started","port":8080,"status":200}`,
		`{"time":"2026-12-23T10:00:02Z","level":"error","msg":"db timeout","service":"orders","status":500}`,
		`ts=2026-12-23T10:00:03Z level=warn msg="slow query" service=orders duration=420ms`,
		`plain unstructured line`,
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
	if stats.TotalLines != 4 || stats.MatchedLines != 2 {
		t.Fatalf("unexpected counts: %+v", stats)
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
	if len(stats.TopErrors) != 1 || stats.TopErrors[0].Message != "db timeout" {
		t.Errorf("unexpected top errors: %+v", stats.TopErrors)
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
