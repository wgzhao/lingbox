package httpbench

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

type stubTransport struct {
	mu        sync.Mutex
	status    int
	body      string
	delay     time.Duration
	gotHost   string
	gotHeader http.Header
}

func (s *stubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	s.mu.Lock()
	s.gotHost = req.Host
	s.gotHeader = req.Header.Clone()
	s.mu.Unlock()
	if s.delay > 0 {
		time.Sleep(s.delay)
	}
	return &http.Response{
		StatusCode: s.status,
		Body:       io.NopCloser(strings.NewReader(s.body)),
		Header:     make(http.Header),
		Request:    req,
	}, nil
}

func TestRunCountAndHostHeader(t *testing.T) {
	tr := &stubTransport{status: 200, body: "hello"}
	h := make(http.Header)
	h.Add("Host", "custom.example")
	h.Add("X-Multi", "1")
	h.Add("X-Multi", "2")

	rep, err := Run(context.Background(), Options{
		URL:         "http://example.local/api",
		Method:      "GET",
		Headers:     h,
		Concurrency: 4,
		Requests:    20,
		Timeout:     5 * time.Second,
		Transport:   tr,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if tr.gotHost != "custom.example" {
		t.Errorf("req.Host = %q, want custom.example", tr.gotHost)
	}
	if !slices.Equal(tr.gotHeader.Values("X-Multi"), []string{"1", "2"}) {
		t.Errorf("X-Multi = %v, want [1 2]", tr.gotHeader.Values("X-Multi"))
	}
	if rep.TotalRequests != 20 || rep.Success != 20 || rep.Status2xx != 20 || rep.Failed != 0 {
		t.Fatalf("unexpected counts: %+v", rep)
	}
	if rep.StatusCodes[200] != 20 || rep.TotalBytes != 100 {
		t.Fatalf("unexpected status/bytes: %+v", rep)
	}
	out := rep.Render()
	if !strings.Contains(out, "QPS") || !strings.Contains(out, "[200] 20 responses") {
		t.Errorf("unexpected render:\n%s", out)
	}
}

func TestRunDuration(t *testing.T) {
	rep, err := Run(context.Background(), Options{
		URL:         "http://example.local/ping",
		Concurrency: 2,
		Duration:    40 * time.Millisecond,
		Timeout:     5 * time.Second,
		Transport:   &stubTransport{status: 204, delay: 5 * time.Millisecond},
	})
	if err != nil {
		t.Fatalf("Run duration: %v", err)
	}
	if rep.TotalRequests == 0 || rep.StatusCodes[204] != rep.Success {
		t.Fatalf("unexpected duration report: %+v", rep)
	}
}

func TestValidationErrors(t *testing.T) {
	cases := []Options{
		{URL: "ftp://example.com", Concurrency: 1, Requests: 1, Timeout: time.Second},
		{URL: "http://example.com", Method: "BAD METHOD", Concurrency: 1, Requests: 1, Timeout: time.Second},
		{URL: "http://example.com", Concurrency: 0, Requests: 10, Timeout: time.Second},
		{URL: "http://example.com", Concurrency: 2, Requests: 0, Timeout: time.Second},
		{URL: "http://example.com", Concurrency: 2, Requests: -5, Timeout: time.Second},
		{URL: "http://example.com", Concurrency: 2, Requests: 5, Timeout: 0},
	}
	for i, tc := range cases {
		if _, err := Run(context.Background(), tc); err == nil {
			t.Errorf("case %d: expected validation error", i)
		}
	}
}
