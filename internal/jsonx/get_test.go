package jsonx

import (
	"testing"
)

func TestGet(t *testing.T) {
	doc := []byte(`{
		"apiVersion": "v1",
		"metadata": {"name": "web", "labels": {"app.kubernetes.io/name": "nginx"}},
		"items": [
			{"id": 1, "name": "alpha"},
			{"id": 2, "name": "beta"},
			{"id": 3, "name": "gamma"}
		]
	}`)

	tests := []struct {
		path    string
		raw     bool
		compact bool
		want    string
	}{
		{".apiVersion", true, false, "v1"},
		{"metadata.name", false, false, `"web"`},
		{`.metadata.labels["app.kubernetes.io/name"]`, true, false, "nginx"},
		{".items[0].name", true, false, "alpha"},
		{".items[-1].id", true, false, "3"},
		{".items[].name", false, true, `["alpha","beta","gamma"]`},
		{".items[*].id", false, true, `[1,2,3]`},
	}

	for _, tc := range tests {
		v, err := Get(doc, tc.path)
		if err != nil {
			t.Fatalf("Get(%q): %v", tc.path, err)
		}
		out, err := FormatValue(v, tc.raw, tc.compact)
		if err != nil {
			t.Fatalf("FormatValue(%q): %v", tc.path, err)
		}
		if string(out) != tc.want {
			t.Errorf("Get(%q) = %q, want %q", tc.path, string(out), tc.want)
		}
	}

	// Missing key & out of bounds.
	if _, err := Get(doc, ".missing"); err == nil {
		t.Errorf("expected error for missing key")
	}
	if _, err := Get(doc, ".items[99]"); err == nil {
		t.Errorf("expected error for out-of-range index")
	}
}
