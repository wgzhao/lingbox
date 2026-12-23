package convert

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEnvParseAndRender(t *testing.T) {
	src := []byte(`
# Database config
export DB_HOST=127.0.0.1 # inline comment
DB_PORT=5432
DB_PASS="hello world\nline2"
SINGLE='raw $value'
`)
	data, err := Parse("env", src)
	if err != nil {
		t.Fatalf("Parse env: %v", err)
	}
	m := data.(map[string]any)
	if m["DB_HOST"] != "127.0.0.1" || m["DB_PORT"] != "5432" || m["SINGLE"] != "raw $value" {
		t.Fatalf("unexpected env parse: %+v", m)
	}
	if m["DB_PASS"] != "hello world\nline2" {
		t.Fatalf("DB_PASS = %q", m["DB_PASS"])
	}

	out, err := Render("env", map[string]any{
		"APP": "demo",
		"DB":  map[string]any{"HOST": "localhost", "PASS": "a b"},
	})
	if err != nil {
		t.Fatalf("Render env: %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "APP=demo") || !strings.Contains(s, "DB_HOST=localhost") || !strings.Contains(s, `DB_PASS="a b"`) {
		t.Fatalf("unexpected env render:\n%s", s)
	}
}

func TestINIParseAndRender(t *testing.T) {
	src := []byte(`
; Global setting
debug = true

[server]
host = 0.0.0.0
port = 8080 # http port

[auth]
secret = "s3cr3t;value"
`)
	data, err := Parse("ini", src)
	if err != nil {
		t.Fatalf("Parse ini: %v", err)
	}
	m := data.(map[string]any)
	if m["debug"] != true {
		t.Fatalf("debug = %#v", m["debug"])
	}
	srv := m["server"].(map[string]any)
	if srv["host"] != "0.0.0.0" || srv["port"] != int64(8080) {
		t.Fatalf("server = %#v", srv)
	}
	auth := m["auth"].(map[string]any)
	if auth["secret"] != "s3cr3t;value" {
		t.Fatalf("auth = %#v", auth)
	}

	rendered, err := Render("ini", m)
	if err != nil {
		t.Fatalf("Render ini: %v", err)
	}
	if !strings.Contains(string(rendered), "[server]") || !strings.Contains(string(rendered), "port = 8080") {
		t.Fatalf("unexpected INI render:\n%s", string(rendered))
	}
}

func TestTOMLParseAndRender(t *testing.T) {
	src := []byte(`
# Service config
title = "lingbox"
ports = [80, 443]

[database]
enabled = true
max_conn = 1_000
meta = { env = "prod", region = "cn" }

[[servers]]
name = "alpha"
ip = "10.0.0.1"

[[servers]]
name = "beta"
ip = "10.0.0.2"
`)
	data, err := Parse("toml", src)
	if err != nil {
		t.Fatalf("Parse toml: %v", err)
	}
	jsonBytes, err := Render("json", data)
	if err != nil {
		t.Fatalf("Render json: %v", err)
	}
	var round map[string]any
	if err := json.Unmarshal(jsonBytes, &round); err != nil {
		t.Fatalf("Unmarshal json: %v", err)
	}
	if round["title"] != "lingbox" {
		t.Fatalf("title = %v", round["title"])
	}
	db := round["database"].(map[string]any)
	if db["max_conn"].(float64) != 1000 {
		t.Fatalf("max_conn = %v", db["max_conn"])
	}
	servers := round["servers"].([]any)
	if len(servers) != 2 {
		t.Fatalf("servers len = %d, want 2", len(servers))
	}

	tomlOut, err := Render("toml", round)
	if err != nil {
		t.Fatalf("Render toml: %v", err)
	}
	s := string(tomlOut)
	if !strings.Contains(s, "[database]") || !strings.Contains(s, "[[servers]]") || !strings.Contains(s, `title = "lingbox"`) {
		t.Fatalf("unexpected TOML render:\n%s", s)
	}
}
