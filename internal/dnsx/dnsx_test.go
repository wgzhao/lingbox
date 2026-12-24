package dnsx

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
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

func TestWireHardening(t *testing.T) {
	// Reject query packet (QR=0).
	q, _, _ := buildQuery("example.com", TypeA)
	if _, err := parseResponse(q); err == nil {
		t.Error("expected error when QR=0")
	}

	// Reject compression loop.
	loop := make([]byte, 14)
	binary.BigEndian.PutUint16(loop[2:4], 0x8180)
	binary.BigEndian.PutUint16(loop[4:6], 1)
	loop[12], loop[13] = 0xC0, 0x0C // points to itself
	if _, err := parseResponse(loop); err == nil {
		t.Error("expected error for compression pointer loop")
	}

	// Reject RDATA name reading past rdLen.
	over := make([]byte, len(q))
	copy(over, q)
	binary.BigEndian.PutUint16(over[2:4], 0x8180)
	binary.BigEndian.PutUint16(over[6:8], 1)
	over = append(over, 0xC0, 0x0C)
	over = binary.BigEndian.AppendUint16(over, TypeCNAME)
	over = binary.BigEndian.AppendUint16(over, 1)
	over = binary.BigEndian.AppendUint32(over, 60)
	over = binary.BigEndian.AppendUint16(over, 2) // rdLen=2, but label claims 5 bytes
	over = append(over, 5, 'a', 'b', 'c', 'd', 'e', 0)
	if _, err := parseResponse(over); err == nil {
		t.Error("expected error when CNAME RDATA overflows rdLen")
	}

	// Reject spaces / >255 bytes in domain name.
	if _, err := encodeDomainName("bad host.com"); err == nil {
		t.Error("expected error for space in domain")
	}
	tooLong := strings.Repeat("a.", 130) + "com"
	if _, err := encodeDomainName(tooLong); err == nil {
		t.Error("expected error for >255 byte domain")
	}
}

func TestEvaluateConsensusAndMalformedResolvConf(t *testing.T) {
	// 0 or 1 successful responder -> insufficient.
	allErr := []*QueryResult{{Error: "timeout"}, {Error: "timeout"}}
	if got := EvaluateConsensus(allErr); got != ConsensusInsufficient {
		t.Errorf("allErr consensus = %q, want insufficient", got)
	}
	oneOK := []*QueryResult{{Rcode: "NOERROR", Answers: []Record{{Value: "1.2.3.4"}}}, {Error: "timeout"}}
	if got := EvaluateConsensus(oneOK); got != ConsensusInsufficient {
		t.Errorf("oneOK consensus = %q, want insufficient", got)
	}
	twoSame := []*QueryResult{
		{Rcode: "NOERROR", Answers: []Record{{Value: "1.2.3.4"}}},
		{Rcode: "NOERROR", Answers: []Record{{Value: "1.2.3.4"}}},
	}
	if got := EvaluateConsensus(twoSame); got != ConsensusConsistent {
		t.Errorf("twoSame consensus = %q, want consistent", got)
	}
	twoDiff := []*QueryResult{
		{Rcode: "NOERROR", Answers: []Record{{Value: "1.2.3.4"}}},
		{Rcode: "NOERROR", Answers: []Record{{Value: "5.6.7.8"}}},
	}
	if got := EvaluateConsensus(twoDiff); got != ConsensusDiffers {
		t.Errorf("twoDiff consensus = %q, want differs", got)
	}

	// Malformed resolv.conf ("nameserver @") must not stack-overflow.
	tmp := filepath.Join(t.TempDir(), "resolv.conf")
	_ = os.WriteFile(tmp, []byte("nameserver @\nnameserver 8.8.8.8\n"), 0o600)
	if got := defaultServerFromFile(tmp); got != "8.8.8.8:53" {
		t.Errorf("defaultServerFromFile = %q, want 8.8.8.8:53", got)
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
	if _, err := ResolveDoHURL("http://insecure.example/dns-query"); err == nil {
		t.Errorf("expected error for plain http:// DoH URL")
	}
	got := CanonicalValues([]Record{{Value: "b"}, {Value: "a"}, {Value: "b"}})
	if !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("CanonicalValues = %v", got)
	}
}

func makeResponseForQuery(query []byte, flags uint16, qtypeOverride uint16, ip net.IP) []byte {
	resp := make([]byte, len(query))
	copy(resp, query)
	binary.BigEndian.PutUint16(resp[2:4], flags)
	if qtypeOverride != 0 {
		// Overwrite QTYPE in question section (4 bytes from end of query).
		binary.BigEndian.PutUint16(resp[len(resp)-4:len(resp)-2], qtypeOverride)
	}
	if ip != nil {
		binary.BigEndian.PutUint16(resp[6:8], 1)
		resp = append(resp, 0xC0, 0x0C)
		resp = binary.BigEndian.AppendUint16(resp, TypeA)
		resp = binary.BigEndian.AppendUint16(resp, 1)
		resp = binary.BigEndian.AppendUint32(resp, 60)
		resp = binary.BigEndian.AppendUint16(resp, 4)
		resp = append(resp, ip.To4()...)
	}
	return resp
}

func TestQueryQTypeMismatchAndTCFallback(t *testing.T) {
	// 1. QTYPE mismatch: asked AAAA, server responds with QTYPE=A -> error.
	resMismatch := Query(context.Background(), QueryOptions{
		Domain: "example.com",
		Type:   TypeAAAA,
		Server: "127.0.0.1:53",
		udpExchange: func(_ context.Context, _ string, q []byte, _ time.Duration) ([]byte, error) {
			return makeResponseForQuery(q, 0x8180, TypeA, nil), nil
		},
	})
	if !strings.Contains(resMismatch.Error, "mismatched DNS response QTYPE") {
		t.Errorf("expected QTYPE mismatch error, got %+v", resMismatch)
	}

	// 2. UDP TC=1 -> TCP fallback succeeds.
	tcpCalled := false
	resTCSuccess := Query(context.Background(), QueryOptions{
		Domain: "example.com",
		Type:   TypeA,
		Server: "127.0.0.1:53",
		udpExchange: func(_ context.Context, _ string, q []byte, _ time.Duration) ([]byte, error) {
			return makeResponseForQuery(q, 0x8380, 0, nil), nil // TC=1
		},
		tcpExchange: func(_ context.Context, _ string, q []byte, _ time.Duration) ([]byte, error) {
			tcpCalled = true
			return makeResponseForQuery(q, 0x8180, 0, net.ParseIP("93.184.216.34")), nil
		},
	})
	if !tcpCalled || resTCSuccess.Error != "" || len(resTCSuccess.Answers) != 1 || resTCSuccess.Answers[0].Value != "93.184.216.34" {
		t.Errorf("TC fallback success failed: tcpCalled=%v res=%+v", tcpCalled, resTCSuccess)
	}

	// 3. UDP TC=1 -> TCP fallback fails -> error surfaced (not swallowed).
	resTCFail := Query(context.Background(), QueryOptions{
		Domain: "example.com",
		Type:   TypeA,
		Server: "127.0.0.1:53",
		udpExchange: func(_ context.Context, _ string, q []byte, _ time.Duration) ([]byte, error) {
			return makeResponseForQuery(q, 0x8380, 0, net.ParseIP("1.2.3.4")), nil // TC=1
		},
		tcpExchange: func(_ context.Context, _ string, _ []byte, _ time.Duration) ([]byte, error) {
			return nil, errors.New("connection refused")
		},
	})
	if !strings.Contains(resTCFail.Error, "TCP fallback failed") {
		t.Errorf("expected TCP fallback failure error, got %+v", resTCFail)
	}

	// 4. UDP TC=1 cut off mid-RR (parseResponse would fail) still triggers TCP fallback.
	midRRTCPCalled := false
	resMidRR := Query(context.Background(), QueryOptions{
		Domain: "example.com",
		Type:   TypeA,
		Server: "127.0.0.1:53",
		udpExchange: func(_ context.Context, _ string, q []byte, _ time.Duration) ([]byte, error) {
			full := makeResponseForQuery(q, 0x8380, 0, net.ParseIP("1.2.3.4")) // TC=1
			return full[:len(full)-3], nil                                     // truncated mid-RDATA
		},
		tcpExchange: func(_ context.Context, _ string, q []byte, _ time.Duration) ([]byte, error) {
			midRRTCPCalled = true
			return makeResponseForQuery(q, 0x8180, 0, net.ParseIP("93.184.216.34")), nil
		},
	})
	if !midRRTCPCalled || resMidRR.Error != "" || len(resMidRR.Answers) != 1 || resMidRR.Answers[0].Value != "93.184.216.34" {
		t.Errorf("mid-RR TC fallback failed: tcpCalled=%v res=%+v", midRRTCPCalled, resMidRR)
	}
}
