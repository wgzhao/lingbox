package ssl

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"
)

func TestMatchCertKey_RSA(t *testing.T) {
	key1, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key1: %v", err)
	}
	key2, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key2: %v", err)
	}

	now := time.Now()
	tmpl := testCertTemplate("Match", "match.example.com", now.Add(-time.Hour), now.Add(24*time.Hour))
	certPEM := pemEncode(createSelfSigned(t, tmpl, key1))
	key1PKCS1 := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key1)})
	key1PKCS8DER, _ := x509.MarshalPKCS8PrivateKey(key1)
	key1PKCS8 := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key1PKCS8DER})
	key2PKCS1 := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key2)})

	res, err := MatchCertKey(certPEM, key1PKCS1)
	if err != nil {
		t.Fatalf("MatchCertKey PKCS1: %v", err)
	}
	if !res.Matched {
		t.Fatalf("expected match for PKCS1 key")
	}
	if res.CertSPKISHA256 != res.PrivSPKISHA256 {
		t.Fatalf("fingerprints differ: %s vs %s", res.CertSPKISHA256, res.PrivSPKISHA256)
	}

	res8, err := MatchCertKey(certPEM, key1PKCS8)
	if err != nil || !res8.Matched {
		t.Fatalf("MatchCertKey PKCS8: err=%v matched=%v", err, res8 != nil && res8.Matched)
	}

	resMismatch, err := MatchCertKey(certPEM, key2PKCS1)
	if err != nil {
		t.Fatalf("MatchCertKey mismatch: %v", err)
	}
	if resMismatch.Matched {
		t.Fatalf("expected mismatch for different key")
	}
}

func TestMatchCertKey_ECDSAAndEd25519(t *testing.T) {
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate EC key: %v", err)
	}
	now := time.Now()
	tmpl := testCertTemplate("EC", "ec.example.com", now.Add(-time.Hour), now.Add(24*time.Hour))
	ecCertDER := createSelfSigned(t, tmpl, ecKey)
	ecKeyDER, _ := x509.MarshalECPrivateKey(ecKey)
	ecKeyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: ecKeyDER})

	res, err := MatchCertKey(ecCertDER, ecKeyPEM) // DER cert + PEM key
	if err != nil || !res.Matched {
		t.Fatalf("ECDSA match failed: err=%v matched=%v", err, res != nil && res.Matched)
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate Ed25519: %v", err)
	}
	edCertDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, priv)
	if err != nil {
		t.Fatalf("create Ed25519 cert: %v", err)
	}
	edKeyDER, _ := x509.MarshalPKCS8PrivateKey(priv)
	resEd, err := MatchCertKey(edCertDER, edKeyDER) // DER + DER
	if err != nil || !resEd.Matched {
		t.Fatalf("Ed25519 match failed: err=%v matched=%v", err, resEd != nil && resEd.Matched)
	}
}

func TestConvertCert(t *testing.T) {
	ecKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	now := time.Now()
	tmpl := testCertTemplate("Convert", "conv.example.com", now.Add(-time.Hour), now.Add(24*time.Hour))
	der := createSelfSigned(t, tmpl, ecKey)
	pemData := pemEncode(der)

	// PEM -> DER
	outDER, err := ConvertCert(pemData, "der")
	if err != nil {
		t.Fatalf("PEM->DER: %v", err)
	}
	if len(outDER) != len(der) {
		t.Fatalf("DER length = %d, want %d", len(outDER), len(der))
	}

	// DER -> PEM
	outPEM, err := ConvertCert(outDER, "pem")
	if err != nil {
		t.Fatalf("DER->PEM: %v", err)
	}
	certs, err := Parse(outPEM)
	if err != nil || len(certs) != 1 {
		t.Fatalf("re-parse PEM: err=%v len=%d", err, len(certs))
	}

	if _, err := ConvertCert(pemData, "pfx"); err == nil {
		t.Fatalf("expected error for unsupported format")
	}
}

func TestEvaluatePeerChainAndSort(t *testing.T) {
	ecKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	now := time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)

	makeCert := func(cn string, nb, na time.Time) *x509.Certificate {
		tmpl := testCertTemplate("T", cn, nb, na)
		tmpl.DNSNames = []string{cn}
		der := createSelfSigned(t, tmpl, ecKey)
		c, _ := x509.ParseCertificate(der)
		return c
	}

	cOK := makeCert("ok.example.com", now.Add(-24*time.Hour), now.Add(90*24*time.Hour))
	cWarn := makeCert("warn.example.com", now.Add(-24*time.Hour), now.Add(10*24*time.Hour))
	cExpired := makeCert("exp.example.com", now.Add(-48*time.Hour), now.Add(-2*24*time.Hour))
	cFuture := makeCert("future.example.com", now.Add(48*time.Hour), now.Add(90*24*time.Hour))

	rOK := evaluatePeerChain(CheckResult{Target: "ok.example.com", Host: "ok.example.com", Port: 443}, []*x509.Certificate{cOK}, 30, now)
	rWarn := evaluatePeerChain(CheckResult{Target: "warn.example.com", Host: "warn.example.com", Port: 443}, []*x509.Certificate{cWarn}, 30, now)
	rExp := evaluatePeerChain(CheckResult{Target: "exp.example.com", Host: "exp.example.com", Port: 443}, []*x509.Certificate{cExpired}, 30, now)
	rFut := evaluatePeerChain(CheckResult{Target: "future.example.com", Host: "future.example.com", Port: 443}, []*x509.Certificate{cFuture}, 30, now)
	rErr := CheckResult{Target: "down.example.com", Status: "error", Error: "connection refused"}

	if rOK.Status != "ok" || rOK.DaysLeft != 90 || !rOK.HostnameOK {
		t.Fatalf("unexpected rOK: %+v", rOK)
	}
	if rWarn.Status != "warn" || rWarn.DaysLeft != 10 {
		t.Fatalf("unexpected rWarn: %+v", rWarn)
	}
	if rExp.Status != "expired" || rExp.DaysLeft != -2 {
		t.Fatalf("unexpected rExp: %+v", rExp)
	}
	if rFut.Status != "not_yet_valid" {
		t.Fatalf("unexpected rFut: %+v", rFut)
	}

	list := []CheckResult{rOK, rWarn, rFut, rExp, rErr}
	SortCheckResults(list)
	wantOrder := []string{"error", "expired", "not_yet_valid", "warn", "ok"}
	for i, want := range wantOrder {
		if list[i].Status != want {
			t.Errorf("pos %d: got %s, want %s", i, list[i].Status, want)
		}
	}
}
