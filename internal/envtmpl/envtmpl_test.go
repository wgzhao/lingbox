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
	for _, k := range []string{
		"DB_PASSWORD", "API_KEY", "KEYBOARD_PASSWORD", "KEYBOARD_API_KEY",
		"MY_SOCKET_TOKEN", "MY_SOCKET_SECRET", "MY_SOCKET_PWD", "MYSQL_PWD",
	} {
		if got := MaskValue(k, "supersecret99"); got != "****" {
			t.Errorf("MaskValue(%s) = %q, want ****", k, got)
		}
	}
	// URL credentials redacted even with '@', '/', or malformed percent-escapes.
	urlCases := map[string]string{
		"postgres://admin:s3cr3t@db.internal:5432/app": "postgres://****@db.internal:5432/app",
		"postgres://user:pa@ss@host/db":                "postgres://****@host/db",
		"postgres://user:secret@host/db%zz":            "postgres://****@host/db%zz",
		"postgres://user:secret@host/db#frag%":         "postgres://****@host/db#frag%",
		"postgres://user:pa/ss@host/db":                "postgres://****@host/db",
		"https://medium.com/@author":                   "https://medium.com/@author",
		"https://example.com:8443/images/@2x.png":      "https://example.com:8443/images/@2x.png",
		"https://example.com/path:tag/@user":           "https://example.com/path:tag/@user",
	}
	for in, want := range urlCases {
		if got := MaskValue("DATABASE_URL", in); got != want {
			t.Errorf("MaskValue(DATABASE_URL, %q) = %q, want %q", in, got, want)
		}
	}
	// Benign variables not masked (including PWD / OLDPWD / SSH_AUTH_SOCK / KEYBOARD_LAYOUT).
	for k, v := range map[string]string{
		"PWD":             "/home/ai",
		"OLDPWD":          "/tmp",
		"KEYBOARD_LAYOUT": "us",
		"SSH_AUTH_SOCK":   "/tmp/ssh.sock",
		"APP_ENV":         "production",
	} {
		if got := MaskValue(k, v); got != v {
			t.Errorf("MaskValue(%s) = %q, want %q", k, got, v)
		}
	}
}
