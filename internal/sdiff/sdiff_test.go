package sdiff

import (
	"strings"
	"testing"
)

func TestDiffData_SemanticAndCrossFormat(t *testing.T) {
	// Identical semantically despite key order and different format (JSON vs YAML).
	jsonA := []byte(`{"b": 2, "a": {"y": true, "x": [1, 2]}}`)
	yamlB := []byte("a:\n  x: [1, 2]\n  y: true\nb: 2\n")

	changes, err := DiffData("json", jsonA, "yaml", yamlB)
	if err != nil {
		t.Fatalf("DiffData identical: %v", err)
	}
	if len(changes) != 0 {
		t.Fatalf("expected 0 changes, got %+v", changes)
	}

	// Modified, added, removed.
	tomlA := []byte("port = 5432\nlegacy = true\n[db]\nhost = \"localhost\"\n")
	tomlB := []byte("port = 5433\ntls = true\n[db]\nhost = \"10.0.0.5\"\n")
	changes, err = DiffData("toml", tomlA, "toml", tomlB)
	if err != nil {
		t.Fatalf("DiffData toml: %v", err)
	}
	if len(changes) != 4 {
		t.Fatalf("got %d changes, want 4: %+v", len(changes), changes)
	}
	rendered := Render(changes, false)
	for _, want := range []string{"~ .db.host", "- .legacy", "~ .port: 5432 -> 5433", "+ .tls = true"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered diff missing %q:\n%s", want, rendered)
		}
	}
}
