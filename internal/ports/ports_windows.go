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
