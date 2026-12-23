package ports

import "testing"

func TestParseProcNet(t *testing.T) {
	sample := `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 12345 1 00000000 100 0 0 10 0
   1: 00000000:0050 00000000:0000 01 00000000:00000000 00:00000000 00000000     0        0 99999 1 00000000 100 0 0 10 0
`
	inodes := map[string]procInfo{"12345": {pid: 4242, name: "nginx"}}
	got := parseProcNet(sample, "tcp", "0A", inodes)
	if len(got) != 1 {
		t.Fatalf("got %d entries, want 1: %+v", len(got), got)
	}
	if got[0].Address != "127.0.0.1" || got[0].Port != 8080 || got[0].PID != 4242 || got[0].Process != "nginx" {
		t.Errorf("unexpected entry: %+v", got[0])
	}
}

func TestParseLsof(t *testing.T) {
	sample := `COMMAND   PID   USER   FD   TYPE             DEVICE SIZE/OFF NODE NAME
nginx    1234 wgzhao    6u  IPv4 0x1234567890abcdef      0t0  TCP 127.0.0.1:8080 (LISTEN)
postgres 5678 wgzhao    7u  IPv6 0x1234567890abcdef      0t0  TCP [::1]:5432 (LISTEN)
dnsmasq  9012   root    4u  IPv4 0x1234567890abcdef      0t0  UDP *:53
client   9999 wgzhao    5u  IPv4 0x1234567890abcdef      0t0  UDP 127.0.0.1:50000->8.8.8.8:53
`
	got := parseLsof(sample)
	if len(got) != 3 {
		t.Fatalf("got %d entries, want 3: %+v", len(got), got)
	}
	filtered := Filter(got, FilterOptions{Port: 5432})
	if len(filtered) != 1 || filtered[0].Process != "postgres" || filtered[0].Proto != "tcp6" || filtered[0].Address != "::1" {
		t.Errorf("unexpected filtered entry: %+v", filtered)
	}
}

func TestParseNetstat(t *testing.T) {
	sample := `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:80             0.0.0.0:0              LISTENING       100
  TCP    [::1]:8443             [::]:0                 LISTENING       200
  TCP    127.0.0.1:50000        1.2.3.4:443            ESTABLISHED     300
  UDP    0.0.0.0:5353           *:*                                    400
`
	pids := map[int]string{100: "httpd.exe", 200: "caddy.exe", 400: "mdns.exe"}
	got := parseNetstat(sample, pids)
	if len(got) != 3 {
		t.Fatalf("got %d entries, want 3: %+v", len(got), got)
	}
	tcpOnly := Filter(got, FilterOptions{TCPOnly: true})
	if len(tcpOnly) != 2 || tcpOnly[0].Port != 80 || tcpOnly[1].Proto != "tcp6" {
		t.Errorf("unexpected tcpOnly: %+v", tcpOnly)
	}
}
