// Package probe provides TCP connectivity probing (tcping), multi-port
// scanning, and HTTP/HTTPS connection timing breakdown (httpstat-style).
package probe

import (
	"cmp"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// TCPSample records one TCP connect probe attempt.
type TCPSample struct {
	Seq     int           `json:"seq"`
	Success bool          `json:"success"`
	RTT     time.Duration `json:"rtt_ns"`
	RTTMs   float64       `json:"rtt_ms"`
	Remote  string        `json:"remote,omitempty"`
	Error   string        `json:"error,omitempty"`
}

// TCPStats summarizes a series of TCP probes.
type TCPStats struct {
	Host     string      `json:"host"`
	Port     int         `json:"port"`
	Sent     int         `json:"sent"`
	Received int         `json:"received"`
	LossPct  float64     `json:"loss_pct"`
	MinMs    float64     `json:"min_ms"`
	AvgMs    float64     `json:"avg_ms"`
	P95Ms    float64     `json:"p95_ms"`
	MaxMs    float64     `json:"max_ms"`
	Samples  []TCPSample `json:"samples"`
}

// TCPingOptions configures TCPing.
type TCPingOptions struct {
	Host     string
	Port     int
	Count    int
	Interval time.Duration
	Timeout  time.Duration
	OnSample func(TCPSample) // optional live callback per probe
}

// TCPing dials host:port Count times and returns per-probe samples and summary
// statistics (min, avg, p95, max, packet loss).
func TCPing(ctx context.Context, opts TCPingOptions) *TCPStats {
	if opts.Count <= 0 {
		opts.Count = 4
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 3 * time.Second
	}
	addr := net.JoinHostPort(opts.Host, strconv.Itoa(opts.Port))
	dialer := &net.Dialer{Timeout: opts.Timeout}

	stats := &TCPStats{
		Host:    opts.Host,
		Port:    opts.Port,
		Samples: make([]TCPSample, 0, opts.Count),
	}

	var rtts []float64
	for seq := 1; seq <= opts.Count; seq++ {
		if ctx.Err() != nil {
			break
		}
		start := time.Now()
		conn, err := dialer.DialContext(ctx, "tcp", addr)
		rtt := time.Since(start)
		ms := float64(rtt) / float64(time.Millisecond)

		sample := TCPSample{
			Seq:   seq,
			RTT:   rtt,
			RTTMs: roundMs(ms),
		}
		stats.Sent++
		if err != nil {
			sample.Error = err.Error()
		} else {
			sample.Success = true
			sample.Remote = conn.RemoteAddr().String()
			conn.Close()
			stats.Received++
			rtts = append(rtts, ms)
		}
		stats.Samples = append(stats.Samples, sample)
		if opts.OnSample != nil {
			opts.OnSample(sample)
		}

		if seq < opts.Count && opts.Interval > 0 {
			timer := time.NewTimer(opts.Interval)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				break
			}
		}
	}

	if stats.Sent > 0 {
		stats.LossPct = roundMs(float64(stats.Sent-stats.Received) / float64(stats.Sent) * 100)
	}
	if len(rtts) > 0 {
		slices.Sort(rtts)
		var sum float64
		for _, v := range rtts {
			sum += v
		}
		stats.MinMs = roundMs(rtts[0])
		stats.MaxMs = roundMs(rtts[len(rtts)-1])
		stats.AvgMs = roundMs(sum / float64(len(rtts)))
		stats.P95Ms = roundMs(percentile(rtts, 95))
	}
	return stats
}

// PortResult reports whether a single TCP port is open.
type PortResult struct {
	Port    int     `json:"port"`
	Open    bool    `json:"open"`
	RTTMs   float64 `json:"rtt_ms"`
	Service string  `json:"service,omitempty"`
	Error   string  `json:"error,omitempty"`
}

// ParsePorts parses a comma-separated list of ports and inclusive ranges
// (e.g. "80,443,8000-8005") into a deduplicated, sorted slice of ports.
func ParsePorts(spec string) ([]int, error) {
	seen := make(map[int]bool)
	var ports []int
	for part := range strings.SplitSeq(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if loStr, hiStr, ok := strings.Cut(part, "-"); ok {
			lo, err1 := strconv.Atoi(strings.TrimSpace(loStr))
			hi, err2 := strconv.Atoi(strings.TrimSpace(hiStr))
			if err1 != nil || err2 != nil || lo < 1 || hi > 65535 || lo > hi {
				return nil, fmt.Errorf("invalid port range %q", part)
			}
			if hi-lo > 10000 {
				return nil, fmt.Errorf("port range %q too large (max 10000 ports per range)", part)
			}
			for p := lo; p <= hi; p++ {
				if !seen[p] {
					seen[p] = true
					ports = append(ports, p)
				}
			}
			continue
		}
		p, err := strconv.Atoi(part)
		if err != nil || p < 1 || p > 65535 {
			return nil, fmt.Errorf("invalid port %q", part)
		}
		if !seen[p] {
			seen[p] = true
			ports = append(ports, p)
		}
	}
	if len(ports) == 0 {
		return nil, fmt.Errorf("no ports specified")
	}
	slices.Sort(ports)
	return ports, nil
}

// ScanPorts probes the given TCP ports on host concurrently and returns
// results sorted by port number.
func ScanPorts(ctx context.Context, host string, ports []int, timeout time.Duration, concurrency int) []PortResult {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	if concurrency <= 0 {
		concurrency = 50
	}
	if concurrency > len(ports) && len(ports) > 0 {
		concurrency = len(ports)
	}

	results := make([]PortResult, len(ports))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, port := range ports {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx, p int) {
			defer wg.Done()
			defer func() { <-sem }()
			dialer := &net.Dialer{Timeout: timeout}
			start := time.Now()
			conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(p)))
			rtt := float64(time.Since(start)) / float64(time.Millisecond)
			r := PortResult{
				Port:    p,
				RTTMs:   roundMs(rtt),
				Service: wellKnownService(p),
			}
			if err != nil {
				r.Error = err.Error()
			} else {
				r.Open = true
				conn.Close()
			}
			results[idx] = r
		}(i, port)
	}
	wg.Wait()
	slices.SortFunc(results, func(a, b PortResult) int {
		return cmp.Compare(a.Port, b.Port)
	})
	return results
}

// HTTPTiming captures phase-by-phase timing for a single HTTP/HTTPS request.
type HTTPTiming struct {
	URL         string  `json:"url"`
	Method      string  `json:"method"`
	RemoteAddr  string  `json:"remote_addr,omitempty"`
	Proto       string  `json:"proto,omitempty"`
	StatusCode  int     `json:"status_code"`
	Status      string  `json:"status"`
	BodyBytes   int64   `json:"body_bytes"`
	TLSVersion  string  `json:"tls_version,omitempty"`
	DNSMs       float64 `json:"dns_ms"`
	TCPMs       float64 `json:"tcp_ms"`
	TLSMs       float64 `json:"tls_ms"`
	TTFBMs      float64 `json:"ttfb_ms"`
	TransferMs  float64 `json:"transfer_ms"`
	TotalMs     float64 `json:"total_ms"`
}

// HTTPTraceOptions configures HTTPTrace.
type HTTPTraceOptions struct {
	URL        string
	Method     string
	Headers    map[string]string
	Timeout    time.Duration
	Insecure   bool
	FollowRedir bool
}

// HTTPTrace performs a single HTTP/HTTPS request with httptrace instrumentation
// and returns phase-by-phase latency measurements.
func HTTPTrace(ctx context.Context, opts HTTPTraceOptions) (*HTTPTiming, error) {
	if _, err := url.ParseRequestURI(opts.URL); err != nil {
		return nil, fmt.Errorf("invalid URL %q: %w", opts.URL, err)
	}
	method := opts.Method
	if method == "" {
		method = http.MethodGet
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	var (
		dnsStart, dnsDone   time.Time
		connStart, connDone time.Time
		tlsStart, tlsDone   time.Time
		gotConn, firstByte  time.Time
		remoteAddr          string
		tlsVer              uint16
	)

	trace := &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) { dnsStart = time.Now() },
		DNSDone:  func(httptrace.DNSDoneInfo) { dnsDone = time.Now() },
		ConnectStart: func(_, _ string) {
			if connStart.IsZero() {
				connStart = time.Now()
			}
		},
		ConnectDone: func(_, addr string, err error) {
			if err == nil && connDone.IsZero() {
				connDone = time.Now()
				remoteAddr = addr
			}
		},
		TLSHandshakeStart: func() { tlsStart = time.Now() },
		TLSHandshakeDone: func(state tls.ConnectionState, err error) {
			if err == nil {
				tlsDone = time.Now()
				tlsVer = state.Version
			}
		},
		GotConn: func(info httptrace.GotConnInfo) {
			gotConn = time.Now()
			if remoteAddr == "" && info.Conn != nil {
				remoteAddr = info.Conn.RemoteAddr().String()
			}
		},
		GotFirstResponseByte: func() { firstByte = time.Now() },
	}

	reqCtx, cancel := context.WithTimeout(httptrace.WithClientTrace(ctx, trace), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, method, opts.URL, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range opts.Headers {
		req.Header.Set(k, v)
	}

	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DisableKeepAlives:     true, // force fresh connection so timings are accurate
		ForceAttemptHTTP2:     true,
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: opts.Insecure},
		ResponseHeaderTimeout: timeout,
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}
	if !opts.FollowRedir {
		client.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	n, err := io.Copy(io.Discard, resp.Body)
	end := time.Now()
	if err != nil {
		return nil, err
	}

	durMs := func(a, b time.Time) float64 {
		if a.IsZero() || b.IsZero() || b.Before(a) {
			return 0
		}
		return roundMs(float64(b.Sub(a)) / float64(time.Millisecond))
	}

	res := &HTTPTiming{
		URL:        opts.URL,
		Method:     method,
		RemoteAddr: remoteAddr,
		Proto:      resp.Proto,
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		BodyBytes:  n,
		TLSVersion: tlsVersionName(tlsVer),
		DNSMs:      durMs(dnsStart, dnsDone),
		TCPMs:      durMs(connStart, connDone),
		TLSMs:      durMs(tlsStart, tlsDone),
		TTFBMs:     durMs(gotConn, firstByte),
		TransferMs: durMs(firstByte, end),
		TotalMs:    durMs(start, end),
	}
	return res, nil
}

func tlsVersionName(v uint16) string {
	switch v {
	case tls.VersionTLS13:
		return "TLSv1.3"
	case tls.VersionTLS12:
		return "TLSv1.2"
	case tls.VersionTLS11:
		return "TLSv1.1"
	case tls.VersionTLS10:
		return "TLSv1.0"
	default:
		return ""
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p / 100.0)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func roundMs(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}

var commonServices = map[int]string{
	21: "ftp", 22: "ssh", 23: "telnet", 25: "smtp", 53: "dns",
	80: "http", 110: "pop3", 123: "ntp", 143: "imap", 389: "ldap",
	443: "https", 465: "smtps", 587: "submission", 636: "ldaps",
	993: "imaps", 995: "pop3s", 1433: "mssql", 1521: "oracle",
	2181: "zookeeper", 2379: "etcd", 3306: "mysql", 3389: "rdp",
	5432: "postgres", 5672: "amqp", 6379: "redis", 6443: "k8s-api",
	8080: "http-alt", 8443: "https-alt", 9090: "prometheus",
	9092: "kafka", 9200: "elasticsearch", 27017: "mongodb",
}

func wellKnownService(port int) string {
	return commonServices[port]
}
