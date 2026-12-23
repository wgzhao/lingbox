//go:build darwin

package ports

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func listPlatform() ([]Entry, error) {
	var entries []Entry
	for _, args := range [][]string{
		{"-nP", "-iTCP", "-sTCP:LISTEN"},
		{"-nP", "-iUDP"},
	} {
		var stdout, stderr bytes.Buffer
		cmd := exec.Command("lsof", args...)
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		if err != nil {
			// lsof exits 1 with empty stderr when no sockets match.
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 && strings.TrimSpace(stderr.String()) == "" && stdout.Len() == 0 {
				continue
			}
			if stdout.Len() == 0 {
				msg := strings.TrimSpace(stderr.String())
				if msg != "" {
					return nil, fmt.Errorf("lsof %v failed: %s", args, msg)
				}
				return nil, fmt.Errorf("lsof %v failed: %w", args, err)
			}
		}
		entries = append(entries, parseLsof(stdout.String())...)
	}
	return entries, nil
}
