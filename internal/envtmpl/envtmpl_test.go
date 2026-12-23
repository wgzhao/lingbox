package envtmpl

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	vars := map[string]string{
		"APP":   "lingbox",
		"EMPTY": "",
		"INNER": "resolved-inner",
		"OTHER": "other-val",
	}
	lookup := func(k string) (string, bool) {
		v, ok := vars[k]
		return v, ok
	}

	tmpl := "app=$APP host=${HOST:-localhost} empty=${EMPTY:-fallback} keep=${EMPTY-fallback} cost=$$100"
	got, err := Render(tmpl, lookup, false)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := "app=lingbox host=localhost empty=fallback keep= cost=$100"
	if got != want {
		t.Fatalf("Render = %q, want %q", got, want)
	}

	// Nested defaults and quoted braces.
	nested, err := Render("a=${UNSET:-${INNER}} b=${UNSET:-$OTHER} c=${UNSET:-\"a}b\"}", lookup, false)
	if err != nil {
		t.Fatalf("Render nested: %v", err)
	}
	wantNested := `a=resolved-inner b=other-val c="a}b"`
	if nested != wantNested {
		t.Fatalf("Render nested = %q, want %q", nested, wantNested)
	}

	// Required variable failure.
	if _, err := Render("db=${DB_PASS:?must set password}", lookup, false); err == nil || !strings.Contains(err.Error(), "must set password") {
		t.Fatalf("expected required error, got %v", err)
	}

	// Strict mode failure on unset var.
	if _, err := Render("port=$PORT", lookup, true); err == nil {
		t.Fatalf("expected strict error for unset $PORT")
	}
}

func TestDiffAndMask(t *testing.T) {
	left := map[string]string{"A": "1", "B": "2", "C": "3"}
	right := map[string]string{"A": "1", "B": "9", "D": "4"}
	d := Diff(left, right)
	if len(d.Missing) != 1 || d.Missing[0] != "C" {
		t.Errorf("Missing = %v, want [C]", d.Missing)
	}
	if len(d.Extra) != 1 || d.Extra[0] != "D" {
		t.Errorf("Extra = %v, want [D]", d.Extra)
	}
	if len(d.Changed) != 1 || d.Changed[0].Key != "B" {
		t.Errorf("Changed = %+v, want [B]", d.Changed)
	}

	// Full masking without leaking prefix/suffix/length.
	if got := MaskValue("DB_PASSWORD", "supersecret99"); got != "****" {
		t.Errorf("MaskValue(DB_PASSWORD) = %q, want ****", got)
	}
	if got := MaskValue("API_KEY", "sk-12345678"); got != "****" {
		t.Errorf("MaskValue(API_KEY) = %q, want ****", got)
	}
	// URL credentials redacted even on DATABASE_URL / REDIS_URL.
	if got := MaskValue("DATABASE_URL", "postgres://admin:s3cr3t@db.internal:5432/app"); got != "postgres://****@db.internal:5432/app" {
		t.Errorf("MaskValue(DATABASE_URL) = %q", got)
	}
	// Benign variables not masked.
	if got := MaskValue("KEYBOARD_LAYOUT", "us"); got != "us" {
		t.Errorf("MaskValue(KEYBOARD_LAYOUT) = %q, want us", got)
	}
	if got := MaskValue("SSH_AUTH_SOCK", "/tmp/ssh.sock"); got != "/tmp/ssh.sock" {
		t.Errorf("MaskValue(SSH_AUTH_SOCK) = %q", got)
	}
	if got := MaskValue("APP_ENV", "production"); got != "production" {
		t.Errorf("MaskValue(APP_ENV) = %q, want production", got)
	}
}
