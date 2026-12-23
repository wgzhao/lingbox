package probe

import (
	"slices"
	"testing"
)

func TestParsePorts(t *testing.T) {
	got, err := ParsePorts("443, 80, 8000-8002, 80")
	if err != nil {
		t.Fatalf("ParsePorts: %v", err)
	}
	want := []int{80, 443, 8000, 8001, 8002}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	for _, bad := range []string{"", "0", "70000", "80-70", "abc", "1-20000"} {
		if _, err := ParsePorts(bad); err == nil {
			t.Errorf("ParsePorts(%q): expected error", bad)
		}
	}
}

func TestPercentileAndService(t *testing.T) {
	vals := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if p95 := percentile(vals, 95); p95 < 9 || p95 > 10 {
		t.Errorf("p95 = %v, expected 9..10", p95)
	}
	if wellKnownService(6379) != "redis" || wellKnownService(6443) != "k8s-api" {
		t.Errorf("unexpected wellKnownService lookup")
	}
}
