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

func listConnsPlatform() ([]Conn, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("netstat", "-anl", "-p", "tcp")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err == nil && stdout.Len() > 0 {
		if conns := parseDarwinNetstat(stdout.String()); len(conns) > 0 {
			return conns, nil
		}
	}

	// Fallback to lsof -nP -iTCP when netstat returns empty (e.g. restricted
	// environments where netstat omits inet PCB entries).
	var lsofOut, lsofErr bytes.Buffer
	lsofCmd := exec.Command("lsof", "-nP", "-iTCP")
	lsofCmd.Stdout = &lsofOut
	lsofCmd.Stderr = &lsofErr
	if err := lsofCmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 && strings.TrimSpace(lsofErr.String()) == "" && lsofOut.Len() == 0 {
			return nil, nil
		}
		if lsofOut.Len() == 0 {
			msg := strings.TrimSpace(lsofErr.String())
			if msg != "" {
				return nil, fmt.Errorf("lsof -nP -iTCP failed: %s", msg)
			}
			return nil, fmt.Errorf("lsof -nP -iTCP failed: %w", err)
		}
	}
	return parseLsofConns(lsofOut.String()), nil
}
