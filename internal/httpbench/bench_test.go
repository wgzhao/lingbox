package httpbench

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type stubTransport struct {
	status int
	body   string
	delay  time.Duration
}

func (s *stubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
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

func TestRunCount(t *testing.T) {
	rep, err := Run(context.Background(), Options{
		URL:         "http://example.local/api",
		Method:      "GET",
		Concurrency: 4,
		Requests:    20,
		Transport:   &stubTransport{status: 200, body: "hello"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if rep.TotalRequests != 20 || rep.Success != 20 || rep.Failed != 0 {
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
		Transport:   &stubTransport{status: 204, delay: 5 * time.Millisecond},
	})
	if err != nil {
		t.Fatalf("Run duration: %v", err)
	}
	if rep.TotalRequests == 0 || rep.StatusCodes[204] != rep.Success {
		t.Fatalf("unexpected duration report: %+v", rep)
	}
}
