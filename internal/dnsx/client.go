package dnsx

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Resolver identifies a named DNS server for multi-resolver comparison.
type Resolver struct {
	Name   string `json:"name"`
	Server string `json:"server"`
}

// PublicResolvers is the default list of resolvers queried by Compare.
var PublicResolvers = []Resolver{
	{Name: "AliDNS", Server: "223.5.5.5:53"},
	{Name: "DNSPod", Server: "119.29.29.29:53"},
	{Name: "114DNS", Server: "114.114.114.114:53"},
	{Name: "Cloudflare", Server: "1.1.1.1:53"},
	{Name: "Google", Server: "8.8.8.8:53"},
}

// DoHPresets maps short names to standard RFC 8484 DoH endpoints.
var DoHPresets = map[string]string{
	"ali":        "https://dns.alidns.com/dns-query",
	"alidns":     "https://dns.alidns.com/dns-query",
	"cloudflare": "https://cloudflare-dns.com/dns-query",
	"cf":         "https://cloudflare-dns.com/dns-query",
	"google":     "https://dns.google/dns-query",
	"quad9":      "https://dns.quad9.net/dns-query",
}

// Consensus status values returned by Compare.
const (
	ConsensusConsistent   = "consistent"
	ConsensusDiffers      = "differs"
	ConsensusInsufficient = "insufficient"
)

// QueryOptions configures Query.
type QueryOptions struct {
	Domain  string
	Type    uint16
	Server  string // host or host:port; defaults to system resolver
	DoHURL  string // if set, queries via RFC 8484 DoH instead of UDP/TCP
	UseTCP  bool
	Timeout time.Duration

	// Optional transport hooks for unit testing.
	udpExchange func(ctx context.Context, server string, query []byte, timeout time.Duration) ([]byte, error)
	tcpExchange func(ctx context.Context, server string, query []byte, timeout time.Duration) ([]byte, error)
}

// QueryResult holds the outcome of a single DNS query.
type QueryResult struct {
	Resolver  string   `json:"resolver,omitempty"`
	Server    string   `json:"server"`
	Domain    string   `json:"domain"`
	Type      string   `json:"type"`
	Rcode     string   `json:"rcode"`
	RTTMs     float64  `json:"rtt_ms"`
	Answers   []Record `json:"answers"`
	Authority []Record `json:"authority,omitempty"`
	Error     string   `json:"error,omitempty"`
}

// DefaultServer reads the first valid nameserver from /etc/resolv.conf, falling
// back to 1.1.1.1:53 when unavailable (e.g. on Windows or minimal containers).
func DefaultServer() string {
	return defaultServerFromFile("/etc/resolv.conf")
}

func defaultServerFromFile(path string) string {
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == "nameserver" {
				if addr, ok := formatServerAddr(fields[1]); ok {
					return addr
				}
			}
		}
	}
	return "1.1.1.1:53"
}

// formatServerAddr normalizes a server string to host:port without falling back
// to DefaultServer (preventing recursion on malformed resolv.conf entries).
func formatServerAddr(s string) (string, bool) {
	s = strings.TrimPrefix(strings.TrimSpace(s), "@")
	if s == "" {
		return "", false
	}
	if h, p, err := net.SplitHostPort(s); err == nil {
		if h == "" || p == "" {
			return "", false
		}
		return net.JoinHostPort(h, p), true
	}
	return net.JoinHostPort(s, "53"), true
}

func normalizeServerAddr(s string) string {
	if addr, ok := formatServerAddr(s); ok {
		return addr
	}
	return DefaultServer()
}

// ResolveDoHURL resolves a preset name (e.g. "cloudflare", "ali") or validates
// an explicit https:// DoH endpoint URL.
func ResolveDoHURL(spec string) (string, error) {
	s := strings.TrimSpace(spec)
	if u, ok := DoHPresets[strings.ToLower(s)]; ok {
		return u, nil
	}
	if strings.HasPrefix(s, "https://") {
		return s, nil
	}
	return "", fmt.Errorf("invalid DoH endpoint %q (use a preset: ali, cloudflare, google, quad9; or an https:// URL)", spec)
}

// Query executes a single DNS lookup over UDP (with TCP fallback on TC), TCP,
// or DoH.
func Query(ctx context.Context, opts QueryOptions) *QueryResult {
	qtype := opts.Type
	if qtype == 0 {
		qtype = TypeA
	}
	domain := strings.TrimSpace(opts.Domain)
	if qtype == TypePTR {
		domain = ReverseAddr(domain)
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 4 * time.Second
	}

	res := &QueryResult{
		Domain: domain,
		Type:   RecordTypeName(qtype),
	}

	pkt, reqID, err := buildQuery(domain, qtype)
	if err != nil {
		res.Error = err.Error()
		return res
	}

	udpFn := opts.udpExchange
	if udpFn == nil {
		udpFn = exchangeUDP
	}
	tcpFn := opts.tcpExchange
	if tcpFn == nil {
		tcpFn = exchangeTCP
	}

	start := time.Now()
	var respBytes []byte
	if opts.DoHURL != "" {
		res.Server = opts.DoHURL
		respBytes, err = exchangeDoH(ctx, opts.DoHURL, pkt, timeout)
	} else {
		srv := normalizeServerAddr(opts.Server)
		res.Server = srv
		if opts.UseTCP {
			respBytes, err = tcpFn(ctx, srv, pkt, timeout)
		} else {
			respBytes, err = udpFn(ctx, srv, pkt, timeout)
			if err == nil && isHeaderTruncated(respBytes) {
				tcpResp, terr := tcpFn(ctx, srv, pkt, timeout)
				if terr != nil {
					err = fmt.Errorf("UDP response truncated and TCP fallback failed: %w", terr)
				} else {
					respBytes = tcpResp
				}
			}
		}
	}
	res.RTTMs = float64(int64(float64(time.Since(start))/float64(time.Millisecond)*100+0.5)) / 100
	if err != nil {
		res.Error = err.Error()
		return res
	}

	msg, err := parseResponse(respBytes)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if opts.DoHURL == "" && msg.ID != reqID {
		res.Error = fmt.Sprintf("mismatched DNS transaction ID (got %d, want %d)", msg.ID, reqID)
		return res
	}
	if len(msg.Questions) > 0 {
		wantName := strings.TrimSuffix(strings.ToLower(domain), ".")
		gotName := strings.TrimSuffix(strings.ToLower(msg.Questions[0].Name), ".")
		if wantName != "" && gotName != wantName {
			res.Error = fmt.Sprintf("mismatched DNS response question %q (expected %q)", msg.Questions[0].Name, domain)
			return res
		}
		if msg.Questions[0].Type != qtype {
			res.Error = fmt.Sprintf("mismatched DNS response QTYPE %s (expected %s)", RecordTypeName(msg.Questions[0].Type), RecordTypeName(qtype))
			return res
		}
	}
	res.Rcode = RcodeName(msg.Rcode)
	res.Answers = msg.Answers
	res.Authority = msg.Authority
	return res
}

// Compare queries all resolvers concurrently and returns results in the same
// order as resolvers, plus a consensus status ("consistent", "differs", or
// "insufficient" when fewer than 2 resolvers succeeded).
func Compare(ctx context.Context, domain string, qtype uint16, resolvers []Resolver, timeout time.Duration) ([]*QueryResult, string) {
	if len(resolvers) == 0 {
		resolvers = PublicResolvers
	}
	results := make([]*QueryResult, len(resolvers))
	var wg sync.WaitGroup
	for i, r := range resolvers {
		wg.Add(1)
		go func(idx int, rv Resolver) {
			defer wg.Done()
			res := Query(ctx, QueryOptions{
				Domain:  domain,
				Type:    qtype,
				Server:  rv.Server,
				Timeout: timeout,
			})
			res.Resolver = rv.Name
			results[idx] = res
		}(i, r)
	}
	wg.Wait()
	return results, EvaluateConsensus(results)
}

// EvaluateConsensus classifies agreement across a set of resolver results.
// At least two successful responses are required to declare consensus.
func EvaluateConsensus(results []*QueryResult) string {
	var baseline string
	succeeded := 0
	differs := false
	for _, r := range results {
		if r == nil || r.Error != "" {
			continue
		}
		succeeded++
		key := r.Rcode + ":" + strings.Join(CanonicalValues(r.Answers), ",")
		if baseline == "" {
			baseline = key
		} else if key != baseline {
			differs = true
		}
	}
	if succeeded < 2 {
		return ConsensusInsufficient
	}
	if differs {
		return ConsensusDiffers
	}
	return ConsensusConsistent
}

// isHeaderTruncated checks the DNS response header QR=1 and TC=1 bits directly
// before full body parsing, so responses cut off mid-RR still trigger TCP retry.
func isHeaderTruncated(pkt []byte) bool {
	if len(pkt) < 12 {
		return false
	}
	flags := binary.BigEndian.Uint16(pkt[2:4])
	return flags&0x8000 != 0 && flags&0x0200 != 0
}

// udpMaxBuf accommodates the maximum possible IPv4/IPv6 UDP payload so valid
// large UDP responses (e.g. exact 4096-byte EDNS0 replies) are never falsely
// treated as truncated.
const udpMaxBuf = 65535

func exchangeUDP(ctx context.Context, server string, query []byte, timeout time.Duration) ([]byte, error) {
	dialer := &net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "udp", server)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := conn.Write(query); err != nil {
		return nil, err
	}
	buf := make([]byte, udpMaxBuf)
	n, err := conn.Read(buf)
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

func exchangeTCP(ctx context.Context, server string, query []byte, timeout time.Duration) ([]byte, error) {
	dialer := &net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp", server)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	framed := make([]byte, 2+len(query))
	binary.BigEndian.PutUint16(framed[0:2], uint16(len(query)))
	copy(framed[2:], query)
	if _, err := conn.Write(framed); err != nil {
		return nil, err
	}
	var lenBuf [2]byte
	if _, err := io.ReadFull(conn, lenBuf[:]); err != nil {
		return nil, err
	}
	respLen := int(binary.BigEndian.Uint16(lenBuf[:]))
	resp := make([]byte, respLen)
	if _, err := io.ReadFull(conn, resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func exchangeDoH(ctx context.Context, endpoint string, query []byte, timeout time.Duration) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(query))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/dns-message")
	req.Header.Set("Accept", "application/dns-message")

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("DoH HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 65536))
}
