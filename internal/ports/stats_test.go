package ports

import (
	"reflect"
	"testing"
)

func TestParsePorts(t *testing.T) {
	got, err := ParsePorts([]string{"80", "443,8080", "80"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []int{80, 443, 8080}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	empty, err := ParsePorts(nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected empty slice, got %v, err=%v", empty, err)
	}

	for _, bad := range [][]string{{"0"}, {"65536"}, {"abc"}, {"80,"}, {""}} {
		if _, err := ParsePorts(bad); err == nil {
			t.Errorf("expected error for %v, got nil", bad)
		}
	}
}

func TestParseStates(t *testing.T) {
	got, err := ParseStates("est, tw, CLOSE_WAIT, fin_wait_1, est")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"ESTABLISHED", "TIME_WAIT", "CLOSE_WAIT", "FIN_WAIT1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	if _, err := ParseStates("INVALID_STATE"); err == nil {
		t.Error("expected error for unknown state")
	}
}

func TestParseProcNetConns(t *testing.T) {
	// 0100007F:0050 = 127.0.0.1:80
	// 0A000001 -> 1.0.0.10, wait: little-endian 0500000A = 10.0.0.5
	sample := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000:0050 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 100 1 00000000 100 0 0 10 0
   1: 0100007F:0050 0500000A:C350 01 00000000:00000000 00:00000000 00000000     0        0 101 1 00000000 100 0 0 10 0
   2: 0100007F:0050 0500000A:C351 06 00000000:00000000 00:00000000 00000000     0        0 102 1 00000000 100 0 0 10 0
`
	got := parseProcNetConns(sample, "tcp")
	if len(got) != 3 {
		t.Fatalf("got %d conns, want 3: %+v", len(got), got)
	}
	if got[0].State != "LISTEN" || got[0].LocalPort != 80 {
		t.Errorf("unexpected listen conn: %+v", got[0])
	}
	if got[1].State != "ESTABLISHED" || got[1].RemoteIP != "10.0.0.5" || got[1].RemotePort != 50000 {
		t.Errorf("unexpected established conn: %+v", got[1])
	}
	if got[2].State != "TIME_WAIT" || got[2].RemoteIP != "10.0.0.5" {
		t.Errorf("unexpected time_wait conn: %+v", got[2])
	}

	// IPv4-mapped IPv6 address (::ffff:10.0.0.5) should normalize to 10.0.0.5.
	// In /proc/net/tcp6, four 32-bit LE words:
	// word0=00000000, word1=00000000, word2=FFFF0000 (-> 00 00 FF FF), word3=0500000A (-> 0A 00 00 05 = 10.0.0.5)
	sample6 := `  sl  local_address                         remote_address                        st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000000000000000000000000000:0050 0000000000000000FFFF00000500000A:C352 01 00000000:00000000 00:00000000 00000000     0        0 103 1 00000000 100 0 0 10 0
`
	got6 := parseProcNetConns(sample6, "tcp6")
	if len(got6) != 1 || got6[0].RemoteIP != "10.0.0.5" || got6[0].State != "ESTABLISHED" {
		t.Fatalf("unexpected IPv4-mapped IPv6 conn: %+v", got6)
	}
}

func TestParseDarwinNetstat(t *testing.T) {
	sample := `Active Internet connections (including servers)
Proto Recv-Q Send-Q  Local Address                                Foreign Address                               (state)
tcp4       0      0  192.168.1.10.80                              10.0.0.5.54321                                ESTABLISHED
tcp4       0      0  192.168.1.10.80                              10.0.0.6.54322                                TIME_WAIT
tcp4       0      0  *.80                                         *.*                                           LISTEN
tcp6       0      0  ::1.443                                      ::1.60001                                     SYN_RCVD
tcp46      0      0  *.8080                                       *.*                                           LISTEN
tcp6       0      0  fe80::1%en0.80                               fe80::2%en0.50000                             FIN_WAIT_1
`
	got := parseDarwinNetstat(sample)
	if len(got) != 6 {
		t.Fatalf("got %d conns, want 6: %+v", len(got), got)
	}
	if got[0].LocalPort != 80 || got[0].RemoteIP != "10.0.0.5" || got[0].State != "ESTABLISHED" {
		t.Errorf("unexpected tcp4 established: %+v", got[0])
	}
	if got[1].State != "TIME_WAIT" || got[1].RemoteIP != "10.0.0.6" {
		t.Errorf("unexpected tcp4 time_wait: %+v", got[1])
	}
	if got[2].State != "LISTEN" || got[2].RemoteIP != "*" {
		t.Errorf("unexpected tcp4 listen: %+v", got[2])
	}
	if got[3].Proto != "tcp6" || got[3].LocalPort != 443 || got[3].State != "SYN_RECV" {
		t.Errorf("unexpected tcp6 syn_rcvd: %+v", got[3])
	}
	if got[5].State != "FIN_WAIT1" || got[5].RemoteIP != "fe80::2%en0" {
		t.Errorf("unexpected tcp6 fin_wait1: %+v", got[5])
	}
}

func TestParseWindowsNetstatConns(t *testing.T) {
	sample := `
Active Connections

  Proto  Local Address          Foreign Address        State
  TCP    0.0.0.0:80             0.0.0.0:0              LISTENING
  TCP    192.168.1.10:80        10.0.0.5:51234         ESTABLISHED
  TCP    192.168.1.10:80        10.0.0.5:51235         TIME_WAIT
  TCP    [::1]:443              [::ffff:10.0.0.9]:9999 CLOSE_WAIT
`
	got := parseWindowsNetstatConns(sample)
	if len(got) != 4 {
		t.Fatalf("got %d conns, want 4: %+v", len(got), got)
	}
	if got[0].State != "LISTEN" || got[0].LocalPort != 80 {
		t.Errorf("unexpected listen: %+v", got[0])
	}
	if got[3].Proto != "tcp6" || got[3].RemoteIP != "10.0.0.9" || got[3].State != "CLOSE_WAIT" {
		t.Errorf("unexpected ipv6 mapped: %+v", got[3])
	}
}

func TestAggregateMultiPortAndIPs(t *testing.T) {
	conns := []Conn{
		{Proto: "tcp", LocalIP: "0.0.0.0", LocalPort: 80, RemoteIP: "0.0.0.0", State: "LISTEN"},
		{Proto: "tcp", LocalIP: "10.0.0.1", LocalPort: 80, RemoteIP: "1.1.1.1", State: "ESTABLISHED"},
		{Proto: "tcp", LocalIP: "10.0.0.1", LocalPort: 80, RemoteIP: "1.1.1.1", State: "ESTABLISHED"},
		{Proto: "tcp", LocalIP: "10.0.0.1", LocalPort: 80, RemoteIP: "1.1.1.1", State: "TIME_WAIT"},
		{Proto: "tcp", LocalIP: "10.0.0.1", LocalPort: 80, RemoteIP: "2.2.2.2", State: "TIME_WAIT"},
		{Proto: "tcp", LocalIP: "10.0.0.1", LocalPort: 80, RemoteIP: "3.3.3.3", State: "CLOSE_WAIT"},
		{Proto: "tcp", LocalIP: "10.0.0.1", LocalPort: 443, RemoteIP: "9.9.9.9", State: "ESTABLISHED"},
	}

	// Default (no IPs), multiple ports including one with 0 connections.
	res := Aggregate(conns, StatsOptions{Ports: []int{80, 8080}})
	if len(res) != 2 {
		t.Fatalf("got %d port stats, want 2", len(res))
	}
	if res[0].Port != 80 || res[0].Total != 6 || res[0].TotalIPs != 3 || len(res[0].IPs) != 0 {
		t.Fatalf("unexpected port 80 stats: %+v", res[0])
	}
	if res[1].Port != 8080 || res[1].Total != 0 {
		t.Fatalf("unexpected port 8080 stats: %+v", res[1])
	}

	// With IPs and TopIPs=2.
	withIPs := Aggregate(conns, StatsOptions{Ports: []int{80}, IncludeIPs: true, TopIPs: 2})
	if len(withIPs[0].IPs) != 2 || withIPs[0].TotalIPs != 3 {
		t.Fatalf("expected top 2 of 3 IPs, got %+v", withIPs[0])
	}
	if withIPs[0].IPs[0].IP != "1.1.1.1" || withIPs[0].IPs[0].Count != 3 {
		t.Errorf("expected top IP 1.1.1.1 with count 3, got %+v", withIPs[0].IPs[0])
	}
	if withIPs[0].IPs[0].States["ESTABLISHED"] != 2 || withIPs[0].IPs[0].States["TIME_WAIT"] != 1 {
		t.Errorf("unexpected per-IP state breakdown: %+v", withIPs[0].IPs[0].States)
	}

	// Filter by state (TIME_WAIT).
	twOnly := Aggregate(conns, StatsOptions{Ports: []int{80}, States: []string{"tw"}, IncludeIPs: true})
	if twOnly[0].Total != 2 || twOnly[0].TotalIPs != 2 || len(twOnly[0].States) != 1 || twOnly[0].States[0].State != "TIME_WAIT" {
		t.Fatalf("unexpected TIME_WAIT filtered stats: %+v", twOnly[0])
	}

	// Global aggregation (empty Ports).
	global := Aggregate(conns, StatsOptions{})
	if len(global) != 1 || global[0].Port != 0 || global[0].Total != 7 {
		t.Fatalf("unexpected global stats: %+v", global)
	}
}

func TestParseLsofConns(t *testing.T) {
	sample := `COMMAND     PID   USER   FD   TYPE             DEVICE SIZE/OFF NODE NAME
rapportd   1001 wgzhao   10u  IPv4 0x1111             0t0  TCP *:49152 (LISTEN)
rapportd   1001 wgzhao   21u  IPv4 0x2222             0t0  TCP 192.168.50.123:49152->192.168.50.117:52454 (ESTABLISHED)
identitys  1022 wgzhao   64u  IPv6 0x3333             0t0  TCP [::1]:1026->[::1]:1025 (ESTABLISHED)
identitys  1022 wgzhao   65u  IPv6 0x3333             0t0  TCP [::1]:1026->[::1]:1025 (ESTABLISHED)
Gemini     1299 wgzhao   11u  IPv4 0x4444             0t0  TCP 192.168.50.123:61599->172.217.117.4:443 (CLOSE_WAIT)
`
	got := parseLsofConns(sample)
	if len(got) != 4 {
		t.Fatalf("got %d conns (expected dedup of 0x3333), want 4: %+v", len(got), got)
	}
	if got[0].State != "LISTEN" || got[0].LocalPort != 49152 || got[0].RemoteIP != "" {
		t.Errorf("unexpected listen: %+v", got[0])
	}
	if got[1].State != "ESTABLISHED" || got[1].RemoteIP != "192.168.50.117" || got[1].RemotePort != 52454 {
		t.Errorf("unexpected established: %+v", got[1])
	}
	if got[2].Proto != "tcp6" || got[2].LocalIP != "::1" || got[2].RemoteIP != "::1" {
		t.Errorf("unexpected ipv6: %+v", got[2])
	}
	if got[3].State != "CLOSE_WAIT" || got[3].RemoteIP != "172.217.117.4" {
		t.Errorf("unexpected close_wait: %+v", got[3])
	}
}
