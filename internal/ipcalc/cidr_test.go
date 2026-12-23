package ipcalc

import (
	"strings"
	"testing"
)

func TestCalcIPv6(t *testing.T) {
	info, err := CalcIPv6("2001:db8::1/64")
	if err != nil {
		t.Fatalf("CalcIPv6: %v", err)
	}
	if info.Network != "2001:db8::/64" {
		t.Errorf("Network = %q, want 2001:db8::/64", info.Network)
	}
	if info.First != "2001:db8::" {
		t.Errorf("First = %q, want 2001:db8::", info.First)
	}
	if info.Last != "2001:db8::ffff:ffff:ffff:ffff" {
		t.Errorf("Last = %q, want 2001:db8::ffff:ffff:ffff:ffff", info.Last)
	}
	if info.TotalPow != "2^64" {
		t.Errorf("TotalPow = %q, want 2^64", info.TotalPow)
	}
	if !strings.Contains(info.Scope, "Documentation") {
		t.Errorf("Scope = %q, want Documentation", info.Scope)
	}
	if info.Expanded != "2001:0db8:0000:0000:0000:0000:0000:0001" {
		t.Errorf("Expanded = %q", info.Expanded)
	}

	// Default prefix /64 when omitted.
	def, err := CalcIPv6("fe80::1")
	if err != nil {
		t.Fatalf("CalcIPv6 default: %v", err)
	}
	if def.Prefix != 64 || !strings.Contains(def.Scope, "Link-Local") {
		t.Errorf("unexpected default IPv6: %+v", def)
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		cidr, target string
		want         bool
	}{
		{"10.0.0.0/8", "10.1.2.3", true},
		{"10.0.0.0/8", "10.1.0.0/16", true},
		{"10.1.0.0/16", "10.0.0.0/8", false},
		{"10.0.0.0/8", "192.168.1.1", false},
		{"2001:db8::/32", "2001:db8:1::/48", true},
		{"2001:db8::/32", "2001:db9::1", false},
		{"10.0.0.0/8", "2001:db8::1", false},
	}
	for _, tc := range tests {
		got, _, _, err := Contains(tc.cidr, tc.target)
		if err != nil {
			t.Fatalf("Contains(%q, %q): %v", tc.cidr, tc.target, err)
		}
		if got != tc.want {
			t.Errorf("Contains(%q, %q) = %v, want %v", tc.cidr, tc.target, got, tc.want)
		}
	}
}

func TestFindOverlaps(t *testing.T) {
	pairs, err := FindOverlaps([]string{"10.0.0.0/16", "192.168.0.0/16", "10.0.1.0/24", "10.0.0.0/16"})
	if err != nil {
		t.Fatalf("FindOverlaps: %v", err)
	}
	if len(pairs) != 3 {
		t.Fatalf("got %d pairs, want 3: %+v", len(pairs), pairs)
	}

	disjoint, err := FindOverlaps([]string{"10.0.0.0/24", "10.0.1.0/24", "172.16.0.0/12"})
	if err != nil {
		t.Fatalf("FindOverlaps disjoint: %v", err)
	}
	if len(disjoint) != 0 {
		t.Fatalf("expected 0 overlaps, got %+v", disjoint)
	}
}

func TestSplitPrefix(t *testing.T) {
	subnets, total, err := SplitPrefix("10.0.0.0/24", 26, 256)
	if err != nil {
		t.Fatalf("SplitPrefix IPv4: %v", err)
	}
	if total.Int64() != 4 || len(subnets) != 4 {
		t.Fatalf("got len=%d total=%s, want 4", len(subnets), total)
	}
	if subnets[0].String() != "10.0.0.0/26" || subnets[3].String() != "10.0.0.192/26" {
		t.Errorf("unexpected subnets: %v", subnets)
	}

	// IPv6 split with cap.
	v6subs, v6total, err := SplitPrefix("2001:db8::/48", 64, 4)
	if err != nil {
		t.Fatalf("SplitPrefix IPv6: %v", err)
	}
	if v6total.Int64() != 65536 || len(v6subs) != 4 {
		t.Fatalf("got len=%d total=%s", len(v6subs), v6total)
	}
	if v6subs[1].String() != "2001:db8:0:1::/64" {
		t.Errorf("second IPv6 subnet = %q, want 2001:db8:0:1::/64", v6subs[1])
	}
}
