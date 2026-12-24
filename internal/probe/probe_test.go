package probe

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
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

func TestValidationErrors(t *testing.T) {
	if _, err := TCPing(context.Background(), TCPingOptions{Host: "127.0.0.1", Port: 80, Count: 0, Timeout: time.Second}); err == nil {
		t.Error("expected error for count=0")
	}
	if _, err := ScanPorts(context.Background(), "example.com:443", []int{80}, time.Second, 10); err == nil {
		t.Error("expected error when host includes port")
	}
	if got, err := NormalizeScanHost("[::1]"); err != nil || got != "::1" {
		t.Errorf("NormalizeScanHost([::1]) = %q, %v; want ::1", got, err)
	}
	if _, err := NormalizeScanHost("[not-an-ip]"); err == nil {
		t.Error("expected error for malformed bracketed host")
	}
	if _, err := ScanPorts(context.Background(), "example.com", []int{80}, time.Second, 0); err == nil {
		t.Error("expected error for concurrency=0")
	}
	if _, err := HTTPTrace(context.Background(), HTTPTraceOptions{URL: "ftp://example.com", Timeout: time.Second}); err == nil {
		t.Error("expected error for non-http scheme")
	}
	if _, err := HTTPTrace(context.Background(), HTTPTraceOptions{URL: "http://example.com", Method: "BAD METHOD", Timeout: time.Second}); err == nil {
		t.Error("expected error for invalid HTTP method")
	}
}

type captureTransport struct {
	gotHost   string
	gotHeader http.Header
	redirects int
}

func (c *captureTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	c.gotHost = req.Host
	c.gotHeader = req.Header.Clone()
	if c.redirects > 0 {
		c.redirects--
		h := make(http.Header)
		h.Set("Location", "http://final.example/ok")
		return &http.Response{
			StatusCode: http.StatusFound,
			Status:     "302 Found",
			Proto:      "HTTP/1.1",
			Header:     h,
			Body:       io.NopCloser(strings.NewReader("")),
			Request:    req,
		}, nil
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Proto:      "HTTP/1.1",
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("ok")),
		Request:    req,
	}, nil
}

func TestHTTPTraceHostHeaderAndMultiValues(t *testing.T) {
	tr := &captureTransport{}
	h := make(http.Header)
	h.Add("Host", "custom.example")
	h.Add("X-Tag", "a")
	h.Add("X-Tag", "b")

	res, err := HTTPTrace(context.Background(), HTTPTraceOptions{
		URL:       "http://127.0.0.1:8080/health",
		Headers:   h,
		Timeout:   2 * time.Second,
		Transport: tr,
	})
	if err != nil {
		t.Fatalf("HTTPTrace: %v", err)
	}
	if tr.gotHost != "custom.example" {
		t.Errorf("req.Host = %q, want custom.example", tr.gotHost)
	}
	if !slices.Equal(tr.gotHeader.Values("X-Tag"), []string{"a", "b"}) {
		t.Errorf("X-Tag = %v, want [a b]", tr.gotHeader.Values("X-Tag"))
	}
	if res.StatusCode != 200 || res.BodyBytes != 2 {
		t.Errorf("unexpected res: %+v", res)
	}
}

func TestHTTPTraceRedirect(t *testing.T) {
	tr := &captureTransport{redirects: 1}
	res, err := HTTPTrace(context.Background(), HTTPTraceOptions{
		URL:         "http://start.example/",
		Timeout:     2 * time.Second,
		FollowRedir: true,
		Transport:   tr,
	})
	if err != nil {
		t.Fatalf("HTTPTrace redirect: %v", err)
	}
	if res.Redirects != 1 || res.FinalURL != "http://final.example/ok" {
		t.Errorf("unexpected redirect res: %+v", res)
	}
}
