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

func TestDiffData_Int64Precision(t *testing.T) {
	a := []byte(`{"id": 9007199254740993}`)
	b := []byte(`{"id": 9007199254740992}`)
	changes, err := DiffData("json", a, "json", b)
	if err != nil {
		t.Fatalf("DiffData int64: %v", err)
	}
	if len(changes) != 1 || changes[0].Path != ".id" {
		t.Fatalf("expected 1 change on .id for >2^53 ints, got %+v", changes)
	}
}

func TestDiffData_MultiDocYAML(t *testing.T) {
	a := []byte("a: 1\n---\nb: 1\n")
	b := []byte("a: 1\n---\nb: 2\n")
	changes, err := DiffData("yaml", a, "yaml", b)
	if err != nil {
		t.Fatalf("DiffData multi-doc YAML: %v", err)
	}
	if len(changes) != 1 || changes[0].Path != "doc[1].b" {
		t.Fatalf("expected change on doc[1].b, got %+v", changes)
	}
}

func TestDiffData_NonObjectRootAndFormatFlag(t *testing.T) {
	changes, err := DiffData("json", []byte(`[1, 2]`), "json", []byte(`[1, 3]`))
	if err != nil || len(changes) != 1 || changes[0].Path != "$[1]" {
		t.Fatalf("unexpected array root diff: err=%v changes=%+v", err, changes)
	}
	l, r, err := ParseFormatFlag("json:yaml")
	if err != nil || l != "json" || r != "yaml" {
		t.Fatalf("ParseFormatFlag(json:yaml) = %q, %q, %v", l, r, err)
	}
}
