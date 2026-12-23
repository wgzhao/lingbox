// Package ports inspects local listening TCP/UDP ports and their owning
// processes across Linux (/proc/net), macOS (lsof), and Windows (netstat).
package ports

import (
	"cmp"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"
)

// Entry represents a single listening socket and its owning process.
type Entry struct {
	Proto   string `json:"proto"` // tcp, tcp6, udp, udp6
	Address string `json:"address"`
	Port    int    `json:"port"`
	PID     int    `json:"pid"`
	Process string `json:"process"`
	User    string `json:"user,omitempty"`
}

// FilterOptions narrows the returned list of listening ports.
type FilterOptions struct {
	Port    int    // > 0 filters to an exact port number
	Process string // case-insensitive substring match on Process
	TCPOnly bool
	UDPOnly bool
}

// List returns local listening sockets matching opts, sorted by port.
func List(opts FilterOptions) ([]Entry, error) {
	all, err := listPlatform()
	if err != nil {
		return nil, err
	}
	return Filter(all, opts), nil
}

// Filter applies opts, deduplicates identical entries, and sorts by port.
func Filter(entries []Entry, opts FilterOptions) []Entry {
	procFilter := strings.ToLower(strings.TrimSpace(opts.Process))
	// Passing both --tcp and --udp acts as a union (show both protocols).
	tcpOnly := opts.TCPOnly && !opts.UDPOnly
	udpOnly := opts.UDPOnly && !opts.TCPOnly

	var out []Entry
	seen := make(map[string]bool, len(entries))
	for _, e := range entries {
		if opts.Port > 0 && e.Port != opts.Port {
			continue
		}
		if tcpOnly && !strings.HasPrefix(e.Proto, "tcp") {
			continue
		}
		if udpOnly && !strings.HasPrefix(e.Proto, "udp") {
			continue
		}
		if procFilter != "" && !strings.Contains(strings.ToLower(e.Process), procFilter) {
			continue
		}
		key := fmt.Sprintf("%s|%s|%d|%d|%s", e.Proto, e.Address, e.Port, e.PID, e.Process)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b Entry) int {
		if c := cmp.Compare(a.Port, b.Port); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Proto, b.Proto); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Address, b.Address); c != 0 {
			return c
		}
		return cmp.Compare(a.PID, b.PID)
	})
	return out
}

// procInfo maps a Linux socket inode to owning PID and process name.
type procInfo struct {
	pid  int
	name string
}

// parseProcNet parses Linux /proc/net/{tcp,tcp6,udp,udp6} content.
// listenState is "0A" for TCP LISTEN or "07" for UDP listening/unconnected.
func parseProcNet(content, proto, listenState string, inodes map[string]procInfo) []Entry {
	is6 := strings.HasSuffix(proto, "6")
	var out []Entry
	for idx, line := range strings.Split(content, "\n") {
		if idx == 0 {
			continue // header
		}
		fields := strings.Fields(line)
		if len(fields) < 10 {
			continue
		}
		if strings.ToUpper(fields[3]) != listenState {
			continue
		}
		addr, port, ok := parseProcAddr(fields[1], is6)
		if !ok || port == 0 {
			continue
		}
		inode := fields[9]
		e := Entry{
			Proto:   proto,
			Address: addr,
			Port:    port,
		}
		if pi, found := inodes[inode]; found {
			e.PID = pi.pid
			e.Process = pi.name
		}
		out = append(out, e)
	}
	return out
}

func parseProcAddr(hexAddrPort string, is6 bool) (string, int, bool) {
	hexIP, hexPort, ok := strings.Cut(hexAddrPort, ":")
	if !ok {
		return "", 0, false
	}
	p, err := strconv.ParseInt(hexPort, 16, 32)
	if err != nil {
		return "", 0, false
	}
	raw, err := hex.DecodeString(hexIP)
	if err != nil {
		return "", 0, false
	}
	if !is6 {
		if len(raw) != 4 {
			return "", 0, false
		}
		// /proc/net/tcp stores IPv4 in host (little-endian) byte order.
		ip := net.IPv4(raw[3], raw[2], raw[1], raw[0])
		return ip.String(), int(p), true
	}
	if len(raw) != 16 {
		return "", 0, false
	}
	// /proc/net/tcp6 stores four 32-bit little-endian words.
	var ip [16]byte
	for w := 0; w < 4; w++ {
		base := w * 4
		ip[base+0] = raw[base+3]
		ip[base+1] = raw[base+2]
		ip[base+2] = raw[base+1]
		ip[base+3] = raw[base+0]
	}
	return net.IP(ip[:]).String(), int(p), true
}

// parseLsof parses `lsof -nP -iTCP -sTCP:LISTEN` or `lsof -nP -iUDP` output.
func parseLsof(output string) []Entry {
	var out []Entry
	for idx, line := range strings.Split(output, "\n") {
		if idx == 0 {
			continue // COMMAND PID USER FD TYPE DEVICE SIZE/OFF NODE NAME
		}
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}
		proc := strings.ReplaceAll(fields[0], `\x20`, " ")
		pid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		user := fields[2]
		ipType := fields[4] // IPv4 or IPv6
		node := strings.ToLower(fields[7]) // tcp or udp
		if node != "tcp" && node != "udp" {
			continue
		}
		name := fields[8]
		// Skip connected UDP endpoints (contain "->").
		if strings.Contains(name, "->") {
			continue
		}
		host, portStr, ok := splitLastColon(name)
		if !ok {
			continue
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port <= 0 {
			continue
		}
		host = strings.Trim(host, "[]")
		proto := node
		if ipType == "IPv6" {
			proto += "6"
		}
		out = append(out, Entry{
			Proto:   proto,
			Address: host,
			Port:    port,
			PID:     pid,
			Process: proc,
			User:    user,
		})
	}
	return out
}

// parseNetstat parses Windows `netstat -ano` output plus an optional PID->name
// map (e.g. from `tasklist /FO CSV /NH`).
func parseNetstat(output string, pidNames map[int]string) []Entry {
	var out []Entry
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		protoRaw := strings.ToLower(fields[0])
		if protoRaw != "tcp" && protoRaw != "udp" {
			continue
		}
		var pidStr string
		if protoRaw == "tcp" {
			if len(fields) < 5 || strings.ToUpper(fields[3]) != "LISTENING" {
				continue
			}
			pidStr = fields[4]
		} else {
			pidStr = fields[3]
		}
		host, portStr, ok := splitLastColon(fields[1])
		if !ok {
			continue
		}
		port, err := strconv.Atoi(portStr)
		if err != nil || port <= 0 {
			continue
		}
		pid, _ := strconv.Atoi(pidStr)
		is6 := strings.HasPrefix(host, "[") || strings.Contains(host, ":")
		host = strings.Trim(host, "[]")
		proto := protoRaw
		if is6 {
			proto += "6"
		}
		out = append(out, Entry{
			Proto:   proto,
			Address: host,
			Port:    port,
			PID:     pid,
			Process: pidNames[pid],
		})
	}
	return out
}

func parseTasklistCSV(output string) map[int]string {
	m := make(map[int]string)
	r := csv.NewReader(strings.NewReader(output))
	rows, err := r.ReadAll()
	if err != nil {
		return m
	}
	for _, row := range rows {
		if len(row) < 2 {
			continue
		}
		if pid, err := strconv.Atoi(strings.TrimSpace(row[1])); err == nil {
			m[pid] = strings.TrimSpace(row[0])
		}
	}
	return m
}

func splitLastColon(s string) (string, string, bool) {
	i := strings.LastIndexByte(s, ':')
	if i < 0 {
		return "", "", false
	}
	return s[:i], s[i+1:], true
}
