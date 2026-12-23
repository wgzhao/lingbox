package dnsx

import (
	"encoding/binary"
	"net"
	"slices"
	"testing"
)

func TestReverseAddr(t *testing.T) {
	if got := ReverseAddr("8.8.4.4"); got != "4.4.8.8.in-addr.arpa" {
		t.Errorf("IPv4 reverse = %q", got)
	}
	if got := ReverseAddr("2001:db8::1"); got != "1.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.0.8.b.d.0.1.0.0.2.ip6.arpa" {
		t.Errorf("IPv6 reverse = %q", got)
	}
	if got := ReverseAddr("example.com"); got != "example.com" {
		t.Errorf("non-IP reverse = %q", got)
	}
}

func TestBuildAndParseWireResponse(t *testing.T) {
	q, id, err := buildQuery("example.com", TypeA)
	if err != nil {
		t.Fatalf("buildQuery: %v", err)
	}

	// Build a synthetic response containing an A record and a TXT record using
	// name compression pointer 0xC00C pointing back to the question name.
	resp := make([]byte, len(q))
	copy(resp, q)
	binary.BigEndian.PutUint16(resp[2:4], 0x8180) // QR=1, RD=1, RA=1, NOERROR
	binary.BigEndian.PutUint16(resp[6:8], 2)      // ANCOUNT = 2

	// Answer 1: A 93.184.216.34, TTL 300.
	resp = append(resp, 0xC0, 0x0C) // pointer to offset 12
	resp = binary.BigEndian.AppendUint16(resp, TypeA)
	resp = binary.BigEndian.AppendUint16(resp, 1) // IN
	resp = binary.BigEndian.AppendUint32(resp, 300)
	resp = binary.BigEndian.AppendUint16(resp, 4)
	resp = append(resp, net.ParseIP("93.184.216.34").To4()...)

	// Answer 2: TXT "v=spf1 -all", TTL 600.
	txt := "v=spf1 -all"
	resp = append(resp, 0xC0, 0x0C)
	resp = binary.BigEndian.AppendUint16(resp, TypeTXT)
	resp = binary.BigEndian.AppendUint16(resp, 1)
	resp = binary.BigEndian.AppendUint32(resp, 600)
	resp = binary.BigEndian.AppendUint16(resp, uint16(1+len(txt)))
	resp = append(resp, byte(len(txt)))
	resp = append(resp, txt...)

	msg, err := parseResponse(resp)
	if err != nil {
		t.Fatalf("parseResponse: %v", err)
	}
	if msg.ID != id || msg.Rcode != 0 || len(msg.Answers) != 2 {
		t.Fatalf("unexpected header/answers: %+v", msg)
	}
	if msg.Answers[0].Name != "example.com" || msg.Answers[0].Type != "A" || msg.Answers[0].Value != "93.184.216.34" || msg.Answers[0].TTL != 300 {
		t.Errorf("answer 0 = %+v", msg.Answers[0])
	}
	if msg.Answers[1].Type != "TXT" || msg.Answers[1].Value != txt {
		t.Errorf("answer 1 = %+v", msg.Answers[1])
	}
}

func TestParseRecordTypesAndDoHPresets(t *testing.T) {
	for _, name := range []string{"a", "AAAA", "cname", "MX", "txt", "NS", "soa", "PTR", "SRV", "CAA"} {
		if _, err := ParseRecordType(name); err != nil {
			t.Errorf("ParseRecordType(%q): %v", name, err)
		}
	}
	if _, err := ParseRecordType("BOGUS"); err == nil {
		t.Errorf("expected error for BOGUS record type")
	}
	u, err := ResolveDoHURL("cloudflare")
	if err != nil || u != "https://cloudflare-dns.com/dns-query" {
		t.Errorf("ResolveDoHURL(cloudflare) = %q, %v", u, err)
	}
	got := CanonicalValues([]Record{{Value: "b"}, {Value: "a"}, {Value: "b"}})
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("CanonicalValues = %v", got)
	}
}
