//go:build windows

package ports

import (
	"os/exec"
)

func listPlatform() ([]Entry, error) {
	out, err := exec.Command("netstat", "-ano").Output()
	if err != nil {
		return nil, err
	}
	var pidNames map[int]string
	if tl, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output(); err == nil {
		pidNames = parseTasklistCSV(string(tl))
	}
	return parseNetstat(string(out), pidNames), nil
}

func listConnsPlatform() ([]Conn, error) {
	var conns []Conn
	var firstErr error
	for _, proto := range []string{"tcp", "tcpv6"} {
		out, err := exec.Command("netstat", "-an", "-p", proto).Output()
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		conns = append(conns, parseWindowsNetstatConns(string(out))...)
	}
	if len(conns) == 0 && firstErr != nil {
		return nil, firstErr
	}
	return conns, nil
}
