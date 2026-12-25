package ports

import (
	"cmp"
	"fmt"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// Conn represents a single TCP socket/connection across platforms.
type Conn struct {
	Proto      string `json:"proto"` // tcp, tcp6
	LocalIP    string `json:"local_ip"`
	LocalPort  int    `json:"local_port"`
	RemoteIP   string `json:"remote_ip"`
	RemotePort int    `json:"remote_port"`
	State      string `json:"state"`
}

// StateCount holds the connection count for a single TCP state.
type StateCount struct {
	State string `json:"state"`
	Count int    `json:"count"`
}

// IPStat holds connection counts for a single remote IP address.
type IPStat struct {
	IP     string         `json:"ip"`
	Count  int            `json:"count"`
	States map[string]int `json:"states,omitempty"`
}

// PortStats holds aggregated TCP connection statistics for a single local port
// (or all ports when Port == 0).
type PortStats struct {
	Port     int          `json:"port"`
	Total    int          `json:"total"`
	States   []StateCount `json:"states"`
	TotalIPs int          `json:"total_ips"`
	IPs      []IPStat     `json:"ips,omitempty"`
}

// StatsOptions controls port/state filtering and remote IP aggregation.
type StatsOptions struct {
	Ports      []int    // empty means aggregate all TCP connections (Port: 0)
	States     []string // optional state filter (canonical names or aliases)
	IncludeIPs bool
	TopIPs     int // <= 0 means no limit
}

// Stats collects active TCP connections on the current platform and returns
// aggregated statistics per requested port (or a single global summary if
// opts.Ports is empty).
func Stats(opts StatsOptions) ([]PortStats, error) {
	conns, err := listConnsPlatform()
	if err != nil {
		return nil, err
	}
	return Aggregate(conns, opts), nil
}

// Aggregate computes per-port (or global) connection statistics from conns.
func Aggregate(conns []Conn, opts StatsOptions) []PortStats {
	var stateFilter map[string]bool
	if len(opts.States) > 0 {
		stateFilter = make(map[string]bool, len(opts.States))
		for _, s := range opts.States {
			if norm, ok := NormalizeState(s); ok {
				stateFilter[norm] = true
			} else if up := strings.ToUpper(strings.TrimSpace(s)); up != "" {
				stateFilter[up] = true
			}
		}
	}

	if len(opts.Ports) == 0 {
		return []PortStats{aggregateGroup(0, conns, stateFilter, opts.IncludeIPs, opts.TopIPs)}
	}

	byPort := make(map[int][]Conn, len(opts.Ports))
	portSet := make(map[int]bool, len(opts.Ports))
	for _, p := range opts.Ports {
		portSet[p] = true
	}
	for _, c := range conns {
		if portSet[c.LocalPort] {
			byPort[c.LocalPort] = append(byPort[c.LocalPort], c)
		}
	}

	out := make([]PortStats, 0, len(opts.Ports))
	for _, p := range opts.Ports {
		out = append(out, aggregateGroup(p, byPort[p], stateFilter, opts.IncludeIPs, opts.TopIPs))
	}
	return out
}

func aggregateGroup(port int, conns []Conn, stateFilter map[string]bool, includeIPs bool, topIPs int) PortStats {
	stateCounts := make(map[string]int)
	ipTotal := make(map[string]int)
	ipStates := make(map[string]map[string]int)
	total := 0

	for _, c := range conns {
		st := c.State
		if norm, ok := NormalizeState(st); ok {
			st = norm
		}
		if len(stateFilter) > 0 && !stateFilter[st] {
			continue
		}
		total++
		stateCounts[st]++

		if st == "LISTEN" {
			continue
		}
		rip := normalizeIP(c.RemoteIP)
		if !isValidRemoteIP(rip) {
			continue
		}
		ipTotal[rip]++
		if includeIPs {
			m := ipStates[rip]
			if m == nil {
				m = make(map[string]int)
				ipStates[rip] = m
			}
			m[st]++
		}
	}

	states := make([]StateCount, 0, len(stateCounts))
	for st, cnt := range stateCounts {
		states = append(states, StateCount{State: st, Count: cnt})
	}
	slices.SortFunc(states, func(a, b StateCount) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(a.State, b.State)
	})

	ps := PortStats{
		Port:     port,
		Total:    total,
		States:   states,
		TotalIPs: len(ipTotal),
	}

	if includeIPs && len(ipTotal) > 0 {
		ips := make([]IPStat, 0, len(ipTotal))
		for ip, cnt := range ipTotal {
			ips = append(ips, IPStat{
				IP:     ip,
				Count:  cnt,
				States: ipStates[ip],
			})
		}
		slices.SortFunc(ips, func(a, b IPStat) int {
			if c := cmp.Compare(b.Count, a.Count); c != 0 {
				return c
			}
			return cmp.Compare(a.IP, b.IP)
		})
		if topIPs > 0 && len(ips) > topIPs {
			ips = ips[:topIPs]
		}
		ps.IPs = ips
	}

	return ps
}

// ParsePorts parses positional/comma-separated port arguments, deduplicating
// while preserving order.
func ParsePorts(args []string) ([]int, error) {
	var out []int
	seen := make(map[int]bool)
	for _, arg := range args {
		for _, part := range strings.Split(arg, ",") {
			s := strings.TrimSpace(part)
			if s == "" {
				return nil, fmt.Errorf("invalid empty port in %q (expected 1-65535)", arg)
			}
			p, err := strconv.Atoi(s)
			if err != nil || p < 1 || p > 65535 {
				return nil, fmt.Errorf("invalid port %q (expected 1-65535)", s)
			}
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out, nil
}

var stateAliases = map[string]string{
	"EST":         "ESTABLISHED",
	"ESTAB":       "ESTABLISHED",
	"ESTABLISHED": "ESTABLISHED",
	"SYN_SENT":    "SYN_SENT",
	"SYNSENT":     "SYN_SENT",
	"SYN_RECV":    "SYN_RECV",
	"SYN_RCVD":    "SYN_RECV",
	"SYNRECV":     "SYN_RECV",
	"SYNRCVD":     "SYN_RECV",
	"FIN_WAIT1":   "FIN_WAIT1",
	"FIN_WAIT_1":  "FIN_WAIT1",
	"FINWAIT1":    "FIN_WAIT1",
	"FW1":         "FIN_WAIT1",
	"FIN_WAIT2":   "FIN_WAIT2",
	"FIN_WAIT_2":  "FIN_WAIT2",
	"FINWAIT2":    "FIN_WAIT2",
	"FW2":         "FIN_WAIT2",
	"TIME_WAIT":   "TIME_WAIT",
	"TIMEWAIT":    "TIME_WAIT",
	"TW":          "TIME_WAIT",
	"CLOSE":       "CLOSE",
	"CLOSED":      "CLOSE",
	"CLOSE_WAIT":  "CLOSE_WAIT",
	"CLOSEWAIT":   "CLOSE_WAIT",
	"CW":          "CLOSE_WAIT",
	"LAST_ACK":    "LAST_ACK",
	"LASTACK":     "LAST_ACK",
	"LISTEN":      "LISTEN",
	"LISTENING":   "LISTEN",
	"CLOSING":     "CLOSING",
}

// NormalizeState maps a TCP state name or common shorthand (case-insensitive)
// to its canonical name (e.g. "est" -> "ESTABLISHED", "tw" -> "TIME_WAIT").
func NormalizeState(s string) (string, bool) {
	key := strings.ToUpper(strings.TrimSpace(s))
	norm, ok := stateAliases[key]
	return norm, ok
}

// ParseStates parses a comma-separated list of TCP state names or aliases.
func ParseStates(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var out []string
	seen := make(map[string]bool)
	for _, part := range strings.Split(raw, ",") {
		s := strings.TrimSpace(part)
		if s == "" {
			continue
		}
		norm, ok := NormalizeState(s)
		if !ok {
			return nil, fmt.Errorf("unknown TCP state %q (e.g. ESTABLISHED/EST, TIME_WAIT/TW, CLOSE_WAIT/CW, SYN_RECV, LISTEN)", s)
		}
		if !seen[norm] {
			seen[norm] = true
			out = append(out, norm)
		}
	}
	return out, nil
}

var procTCPStates = map[string]string{
	"01": "ESTABLISHED",
	"02": "SYN_SENT",
	"03": "SYN_RECV",
	"04": "FIN_WAIT1",
	"05": "FIN_WAIT2",
	"06": "TIME_WAIT",
	"07": "CLOSE",
	"08": "CLOSE_WAIT",
	"09": "LAST_ACK",
	"0A": "LISTEN",
	"0B": "CLOSING",
}

// parseProcNetConns parses all TCP connections from Linux /proc/net/tcp or tcp6.
func parseProcNetConns(content, proto string) []Conn {
	is6 := strings.HasSuffix(proto, "6")
	var out []Conn
	for idx, line := range strings.Split(content, "\n") {
		if idx == 0 {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		localIP, localPort, ok := parseProcAddr(fields[1], is6)
		if !ok || localPort <= 0 {
			continue
		}
		remoteIP, remotePort, ok := parseProcAddr(fields[2], is6)
		if !ok {
			continue
		}
		stateHex := strings.ToUpper(fields[3])
		state, known := procTCPStates[stateHex]
		if !known {
			state = "UNKNOWN(" + stateHex + ")"
		}
		out = append(out, Conn{
			Proto:      proto,
			LocalIP:    normalizeIP(localIP),
			LocalPort:  localPort,
			RemoteIP:   normalizeIP(remoteIP),
			RemotePort: remotePort,
			State:      state,
		})
	}
	return out
}

// parseDarwinNetstat parses macOS `netstat -anl -p tcp` output.
func parseDarwinNetstat(output string) []Conn {
	var out []Conn
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		protoRaw := strings.ToLower(fields[0])
		var proto string
		switch protoRaw {
		case "tcp4", "tcp":
			proto = "tcp"
		case "tcp6", "tcp46":
			proto = "tcp6"
		default:
			continue
		}
		localIP, localPort, ok := splitDarwinAddr(fields[3])
		if !ok || localPort <= 0 {
			continue
		}
		remoteIP, remotePort, ok := splitDarwinAddr(fields[4])
		if !ok {
			continue
		}
		state := strings.ToUpper(fields[5])
		if norm, ok := NormalizeState(state); ok {
			state = norm
		}
		out = append(out, Conn{
			Proto:      proto,
			LocalIP:    normalizeIP(localIP),
			LocalPort:  localPort,
			RemoteIP:   normalizeIP(remoteIP),
			RemotePort: remotePort,
			State:      state,
		})
	}
	return out
}

// splitDarwinAddr splits macOS netstat endpoints like "127.0.0.1.8080",
// "::1.443", "fe80::1%en0.1024", "*.8080", or "*.*".
func splitDarwinAddr(s string) (string, int, bool) {
	i := strings.LastIndexByte(s, '.')
	if i < 0 {
		return "", 0, false
	}
	host := s[:i]
	portStr := s[i+1:]
	if portStr == "*" {
		return host, 0, true
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 0 {
		return "", 0, false
	}
	return host, port, true
}

// parseLsofConns parses `lsof -nP -iTCP` output as a fallback on macOS when
// `netstat -anl -p tcp` returns no TCP entries. Duplicate file descriptors
// referencing the same kernel socket (identical DEVICE column) are counted once.
func parseLsofConns(output string) []Conn {
	var out []Conn
	seenDevice := make(map[string]bool)
	for idx, line := range strings.Split(output, "\n") {
		if idx == 0 {
			continue // COMMAND PID USER FD TYPE DEVICE SIZE/OFF NODE NAME
		}
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}
		if strings.ToLower(fields[7]) != "tcp" {
			continue
		}
		device := fields[5]
		if device != "" && device != "0x0" {
			if seenDevice[device] {
				continue
			}
			seenDevice[device] = true
		}

		proto := "tcp"
		if fields[4] == "IPv6" {
			proto = "tcp6"
		}

		name := fields[8]
		state := ""
		if len(fields) >= 10 {
			st := strings.Trim(fields[9], "()")
			if norm, ok := NormalizeState(st); ok {
				state = norm
			} else if st != "" {
				state = strings.ToUpper(st)
			}
		}
		if state == "" {
			continue
		}

		localPart, remotePart, hasRemote := strings.Cut(name, "->")
		localHost, localPortStr, ok := splitLastColon(localPart)
		if !ok {
			continue
		}
		localPort, err := strconv.Atoi(localPortStr)
		if err != nil || localPort <= 0 {
			continue
		}

		var remoteIP string
		var remotePort int
		if hasRemote {
			rh, rpStr, ok := splitLastColon(remotePart)
			if ok {
				remoteIP = normalizeIP(rh)
				remotePort, _ = strconv.Atoi(rpStr)
			}
		}

		out = append(out, Conn{
			Proto:      proto,
			LocalIP:    normalizeIP(localHost),
			LocalPort:  localPort,
			RemoteIP:   remoteIP,
			RemotePort: remotePort,
			State:      state,
		})
	}
	return out
}

// parseWindowsNetstatConns parses Windows `netstat -an -p tcp` / `tcpv6` output.
func parseWindowsNetstatConns(output string) []Conn {
	var out []Conn
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		if strings.ToLower(fields[0]) != "tcp" {
			continue
		}
		localHost, localPortStr, ok := splitLastColon(fields[1])
		if !ok {
			continue
		}
		localPort, err := strconv.Atoi(localPortStr)
		if err != nil || localPort <= 0 {
			continue
		}
		remoteHost, remotePortStr, ok := splitLastColon(fields[2])
		if !ok {
			continue
		}
		remotePort := 0
		if remotePortStr != "*" {
			p, err := strconv.Atoi(remotePortStr)
			if err != nil || p < 0 {
				continue
			}
			remotePort = p
		}
		is6 := strings.HasPrefix(localHost, "[") || strings.Contains(localHost, ":")
		proto := "tcp"
		if is6 {
			proto = "tcp6"
		}
		state := strings.ToUpper(fields[3])
		if norm, ok := NormalizeState(state); ok {
			state = norm
		}
		out = append(out, Conn{
			Proto:      proto,
			LocalIP:    normalizeIP(localHost),
			LocalPort:  localPort,
			RemoteIP:   normalizeIP(remoteHost),
			RemotePort: remotePort,
			State:      state,
		})
	}
	return out
}

func normalizeIP(raw string) string {
	s := strings.Trim(strings.TrimSpace(raw), "[]")
	if s == "" || s == "*" {
		return s
	}
	if addr, err := netip.ParseAddr(s); err == nil {
		return addr.Unmap().String()
	}
	return s
}

func isValidRemoteIP(ip string) bool {
	if ip == "" || ip == "*" {
		return false
	}
	if addr, err := netip.ParseAddr(ip); err == nil {
		return !addr.IsUnspecified()
	}
	return ip != "0.0.0.0" && ip != "::"
}
