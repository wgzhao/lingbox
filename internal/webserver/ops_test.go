package webserver

import (
	"bytes"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestEchoHandler(t *testing.T) {
	var dump bytes.Buffer
	h := EchoHandler(EchoOptions{
		Status: http.StatusCreated,
		Out:    &dump,
	})

	req := httptest.NewRequest(http.MethodPost, "/hook/deploy?env=prod", strings.NewReader(`{"event":"release","ok":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Token", "secret-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	var resp struct {
		Method  string              `json:"method"`
		Path    string              `json:"path"`
		Query   map[string][]string `json:"query"`
		Headers map[string]string   `json:"headers"`
		Body    string              `json:"body"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal echo response: %v", err)
	}
	if resp.Method != "POST" || resp.Path != "/hook/deploy" {
		t.Errorf("unexpected method/path: %+v", resp)
	}
	if resp.Headers["X-Token"] != "secret-123" {
		t.Errorf("missing X-Token header: %+v", resp.Headers)
	}
	if !strings.Contains(dump.String(), "POST /hook/deploy?env=prod") || !strings.Contains(dump.String(), `"event": "release"`) {
		t.Errorf("unexpected dump:\n%s", dump.String())
	}
}

func TestEchoHandlerDelay(t *testing.T) {
	h := EchoHandler(EchoOptions{Delay: 25 * time.Millisecond})
	start := time.Now()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/slow", nil))
	if time.Since(start) < 20*time.Millisecond {
		t.Fatalf("expected delay >= 20ms, elapsed %v", time.Since(start))
	}
}

func TestBasicAuth(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	if _, err := BasicAuth(inner, "missingcolon"); err == nil {
		t.Fatalf("expected error for invalid --auth format")
	}

	h, err := BasicAuth(inner, "admin:s3cr3t")
	if err != nil {
		t.Fatalf("BasicAuth: %v", err)
	}

	// Missing credentials.
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec1.Code != http.StatusUnauthorized || !strings.Contains(rec1.Header().Get("WWW-Authenticate"), "Basic") {
		t.Fatalf("unauthenticated: code=%d header=%q", rec1.Code, rec1.Header().Get("WWW-Authenticate"))
	}

	// Wrong password.
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.SetBasicAuth("admin", "wrong")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("wrong pass: code=%d, want 401", rec2.Code)
	}

	// Valid credentials.
	req3 := httptest.NewRequest(http.MethodGet, "/", nil)
	req3.SetBasicAuth("admin", "s3cr3t")
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK || rec3.Body.String() != "ok" {
		t.Fatalf("valid auth: code=%d body=%q", rec3.Code, rec3.Body.String())
	}
}

func TestGenerateSelfSignedTLS(t *testing.T) {
	cfg, err := generateSelfSignedTLS("127.0.0.1")
	if err != nil {
		t.Fatalf("generateSelfSignedTLS: %v", err)
	}
	if len(cfg.Certificates) != 1 {
		t.Fatalf("expected 1 cert, got %d", len(cfg.Certificates))
	}
	cert, err := x509.ParseCertificate(cfg.Certificates[0].Certificate[0])
	if err != nil {
		t.Fatalf("parse generated cert: %v", err)
	}
	if err := cert.VerifyHostname("localhost"); err != nil {
		t.Errorf("localhost SAN verification failed: %v", err)
	}
	if err := cert.VerifyHostname("127.0.0.1"); err != nil {
		t.Errorf("127.0.0.1 SAN verification failed: %v", err)
	}
}
