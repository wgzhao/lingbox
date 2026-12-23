// Package httpbench provides a lightweight concurrent HTTP/HTTPS load tester
// similar to hey/wrk, reporting QPS, status code breakdown, latency
// percentiles, and an ASCII latency histogram.
package httpbench

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Options configures a benchmark run.
type Options struct {
	URL              string
	Method           string
	Headers          http.Header
	Body             []byte
	Concurrency      int
	Requests         int           // total requests (ignored when Duration > 0)
	Duration         time.Duration // run for a fixed duration instead of a request count
	Timeout          time.Duration // per-request timeout
	Insecure         bool
	DisableKeepAlive bool
	Transport        http.RoundTripper // optional override for testing
}

// Bucket is one bin of the latency histogram.
type Bucket struct {
	UpperMs float64 `json:"upper_ms"`
	Count   int     `json:"count"`
}

// Report summarizes a completed benchmark run.
type Report struct {
	URL           string         `json:"url"`
	Method        string         `json:"method"`
	Concurrency   int            `json:"concurrency"`
	TotalRequests int            `json:"total_requests"`
	Success       int            `json:"success"`     // completed HTTP responses (all status codes)
	Status2xx     int            `json:"status_2xx"`  // HTTP 2xx responses
	Non2xx        int            `json:"non_2xx"`     // non-2xx HTTP responses
	Failed        int            `json:"failed"`      // network/transport/timeout errors
	DurationSec   float64        `json:"duration_sec"`
	QPS           float64        `json:"qps"`
	TotalBytes    int64          `json:"total_bytes"`
	StatusCodes   map[int]int    `json:"status_codes"`
	Errors        map[string]int `json:"errors,omitempty"`
	MinMs         float64        `json:"min_ms"`
	AvgMs         float64        `json:"avg_ms"`
	P50Ms         float64        `json:"p50_ms"`
	P90Ms         float64        `json:"p90_ms"`
	P95Ms         float64        `json:"p95_ms"`
	P99Ms         float64        `json:"p99_ms"`
	MaxMs         float64        `json:"max_ms"`
	Histogram     []Bucket       `json:"histogram,omitempty"`
}

type sample struct {
	status int
	bytes  int64
	ms     float64
	err    string
}

// Run executes the HTTP benchmark and returns the aggregated Report.
func Run(ctx context.Context, opts Options) (*Report, error) {
	u, err := url.ParseRequestURI(opts.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("invalid HTTP(S) URL %q", opts.URL)
	}
	method := strings.ToUpper(strings.TrimSpace(opts.Method))
	if method == "" {
		method = http.MethodGet
	}
	for i := 0; i < len(method); i++ {
		c := method[i]
		if !((c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return nil, fmt.Errorf("invalid HTTP method %q", opts.Method)
		}
	}
	if opts.Concurrency <= 0 {
		return nil, fmt.Errorf("concurrency (-c) must be positive, got %d", opts.Concurrency)
	}
	if opts.Duration < 0 {
		return nil, fmt.Errorf("duration (-z) cannot be negative, got %s", opts.Duration)
	}
	if opts.Duration == 0 && opts.Requests <= 0 {
		return nil, fmt.Errorf("requests (-n) must be positive, got %d", opts.Requests)
	}
	if opts.Timeout <= 0 {
		return nil, fmt.Errorf("timeout (-t) must be positive, got %s", opts.Timeout)
	}

	conc := opts.Concurrency
	totalReqs := opts.Requests
	if opts.Duration == 0 && conc > totalReqs {
		conc = totalReqs
	}

	rt := opts.Transport
	if rt == nil {
		tr := &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			MaxIdleConns:        conc * 2,
			MaxIdleConnsPerHost: conc * 2,
			DisableKeepAlives:   opts.DisableKeepAlive,
			ForceAttemptHTTP2:   true,
			TLSClientConfig:     &tls.Config{InsecureSkipVerify: opts.Insecure},
		}
		defer tr.CloseIdleConnections()
		rt = tr
	}
	client := &http.Client{
		Transport: rt,
		Timeout:   opts.Timeout,
	}

	runCtx := ctx
	var cancel context.CancelFunc
	if opts.Duration > 0 {
		runCtx, cancel = context.WithTimeout(ctx, opts.Duration)
		defer cancel()
	}

	var dispatched atomic.Int64
	var mu sync.Mutex
	var samples []sample

	doOne := func() sample {
		var bodyReader io.Reader
		if len(opts.Body) > 0 {
			bodyReader = bytes.NewReader(opts.Body)
		}
		req, err := http.NewRequestWithContext(runCtx, method, opts.URL, bodyReader)
		if err != nil {
			return sample{err: err.Error()}
		}
		for k, vals := range opts.Headers {
			if strings.EqualFold(k, "Host") {
				if len(vals) > 0 {
					req.Host = vals[len(vals)-1]
				}
				continue
			}
			for _, v := range vals {
				req.Header.Add(k, v)
			}
		}
		start := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			return sample{ms: float64(time.Since(start)) / float64(time.Millisecond), err: err.Error()}
		}
		n, copyErr := io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		ms := float64(time.Since(start)) / float64(time.Millisecond)
		if copyErr != nil {
			return sample{status: resp.StatusCode, bytes: n, ms: ms, err: copyErr.Error()}
		}
		return sample{status: resp.StatusCode, bytes: n, ms: ms}
	}

	startWall := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < conc; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := make([]sample, 0, 64)
			for {
				if runCtx.Err() != nil {
					break
				}
				if opts.Duration <= 0 {
					if int(dispatched.Add(1)) > totalReqs {
						break
					}
				}
				s := doOne()
				// Ignore cancellation error on the final in-flight request when -z expires.
				if opts.Duration > 0 && runCtx.Err() != nil && s.err != "" {
					break
				}
				local = append(local, s)
			}
			mu.Lock()
			samples = append(samples, local...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	elapsed := time.Since(startWall)

	return summarize(opts.URL, method, conc, elapsed, samples), nil
}

func summarize(targetURL, method string, conc int, elapsed time.Duration, samples []sample) *Report {
	rep := &Report{
		URL:           targetURL,
		Method:        method,
		Concurrency:   conc,
		TotalRequests: len(samples),
		DurationSec:   round2(elapsed.Seconds()),
		StatusCodes:   make(map[int]int),
		Errors:        make(map[string]int),
	}
	if elapsed.Seconds() > 0 {
		rep.QPS = round2(float64(len(samples)) / elapsed.Seconds())
	}

	latencies := make([]float64, 0, len(samples))
	var sum float64
	for _, s := range samples {
		rep.TotalBytes += s.bytes
		if s.err != "" {
			rep.Failed++
			rep.Errors[s.err]++
			continue
		}
		rep.Success++
		if s.status >= 200 && s.status < 300 {
			rep.Status2xx++
		} else {
			rep.Non2xx++
		}
		rep.StatusCodes[s.status]++
		latencies = append(latencies, s.ms)
		sum += s.ms
	}

	if len(latencies) > 0 {
		slices.Sort(latencies)
		rep.MinMs = round2(latencies[0])
		rep.MaxMs = round2(latencies[len(latencies)-1])
		rep.AvgMs = round2(sum / float64(len(latencies)))
		rep.P50Ms = round2(percentile(latencies, 50))
		rep.P90Ms = round2(percentile(latencies, 90))
		rep.P95Ms = round2(percentile(latencies, 95))
		rep.P99Ms = round2(percentile(latencies, 99))
		rep.Histogram = buildHistogram(latencies, 8)
	}
	return rep
}

func buildHistogram(sorted []float64, bins int) []Bucket {
	if len(sorted) == 0 || bins <= 0 {
		return nil
	}
	lo, hi := sorted[0], sorted[len(sorted)-1]
	if hi <= lo {
		return []Bucket{{UpperMs: round2(hi), Count: len(sorted)}}
	}
	step := (hi - lo) / float64(bins)
	out := make([]Bucket, bins)
	for i := 0; i < bins; i++ {
		out[i].UpperMs = round2(lo + step*float64(i+1))
	}
	for _, v := range sorted {
		idx := int((v - lo) / step)
		if idx >= bins {
			idx = bins - 1
		}
		out[idx].Count++
	}
	return out
}

// Render formats the benchmark Report into a human-readable summary with an
// ASCII latency histogram.
func (r *Report) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Target      : %s %s\n", r.Method, r.URL)
	fmt.Fprintf(&b, "Concurrency : %d\n", r.Concurrency)
	fmt.Fprintf(&b, "Duration    : %.2fs\n", r.DurationSec)
	fmt.Fprintf(&b, "Requests    : %d total (%d responses: %d 2xx, %d non-2xx; %d errors)\n",
		r.TotalRequests, r.Success, r.Status2xx, r.Non2xx, r.Failed)
	fmt.Fprintf(&b, "QPS         : %.2f req/s\n", r.QPS)
	fmt.Fprintf(&b, "Transferred : %d bytes\n", r.TotalBytes)

	if r.Success > 0 {
		b.WriteString("\nLatency (ms):\n")
		fmt.Fprintf(&b, "  Min / Avg / Max : %.2f / %.2f / %.2f\n", r.MinMs, r.AvgMs, r.MaxMs)
		fmt.Fprintf(&b, "  P50 / P90 / P95 / P99 : %.2f / %.2f / %.2f / %.2f\n",
			r.P50Ms, r.P90Ms, r.P95Ms, r.P99Ms)
	}

	if len(r.Histogram) > 0 {
		b.WriteString("\nLatency histogram:\n")
		maxCount := 0
		for _, bk := range r.Histogram {
			if bk.Count > maxCount {
				maxCount = bk.Count
			}
		}
		for _, bk := range r.Histogram {
			barLen := 0
			if maxCount > 0 {
				barLen = int(math.Round(float64(bk.Count) / float64(maxCount) * 32))
			}
			fmt.Fprintf(&b, "  <= %7.2fms [%5d] %s\n", bk.UpperMs, bk.Count, strings.Repeat("■", barLen))
		}
	}

	if len(r.StatusCodes) > 0 {
		b.WriteString("\nStatus codes:\n")
		codes := make([]int, 0, len(r.StatusCodes))
		for c := range r.StatusCodes {
			codes = append(codes, c)
		}
		slices.Sort(codes)
		for _, c := range codes {
			fmt.Fprintf(&b, "  [%d] %d responses\n", c, r.StatusCodes[c])
		}
	}

	if len(r.Errors) > 0 {
		b.WriteString("\nErrors:\n")
		msgs := make([]string, 0, len(r.Errors))
		for msg := range r.Errors {
			msgs = append(msgs, msg)
		}
		slices.Sort(msgs)
		for _, msg := range msgs {
			fmt.Fprintf(&b, "  [%d] %s\n", r.Errors[msg], msg)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(float64(len(sorted))*p/100.0)) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
