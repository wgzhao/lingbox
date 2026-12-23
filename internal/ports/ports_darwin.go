//go:build darwin

package ports

import (
	"os/exec"
)

func listPlatform() ([]Entry, error) {
	var entries []Entry
	for _, args := range [][]string{
		{"-nP", "-iTCP", "-sTCP:LISTEN"},
		{"-nP", "-iUDP"},
	} {
		out, err := exec.Command("lsof", args...).Output()
		if err != nil && len(out) == 0 {
			// lsof exits 1 when no matching files/sockets exist; ignore empty result.
			continue
		}
		entries = append(entries, parseLsof(string(out))...)
	}
	return entries, nil
}
