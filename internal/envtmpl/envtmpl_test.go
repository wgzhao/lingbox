package envtmpl

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	vars := map[string]string{
		"APP":   "lingbox",
		"EMPTY": "",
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

	if got := MaskValue("DB_PASSWORD", "supersecret99"); got != "su****99" {
		t.Errorf("MaskValue = %q, want su****99", got)
	}
	if got := MaskValue("API_TOKEN", "short"); got != "****" {
		t.Errorf("MaskValue short = %q, want ****", got)
	}
	if got := MaskValue("APP_ENV", "production"); got != "production" {
		t.Errorf("MaskValue non-secret = %q, want production", got)
	}
}
