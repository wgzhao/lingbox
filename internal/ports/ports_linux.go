//go:build linux

package ports

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func listPlatform() ([]Entry, error) {
	inodes := scanProcInodes()
	var entries []Entry
	files := []struct {
		path  string
		proto string
		state string
	}{
		{"/proc/net/tcp", "tcp", "0A"},
		{"/proc/net/tcp6", "tcp6", "0A"},
		{"/proc/net/udp", "udp", "07"},
		{"/proc/net/udp6", "udp6", "07"},
	}
	for _, f := range files {
		data, err := os.ReadFile(f.path)
		if err != nil {
			continue
		}
		entries = append(entries, parseProcNet(string(data), f.proto, f.state, inodes)...)
	}
	return entries, nil
}

func listConnsPlatform() ([]Conn, error) {
	var conns []Conn
	files := []struct {
		path  string
		proto string
	}{
		{"/proc/net/tcp", "tcp"},
		{"/proc/net/tcp6", "tcp6"},
	}
	for _, f := range files {
		data, err := os.ReadFile(f.path)
		if err != nil {
			continue
		}
		conns = append(conns, parseProcNetConns(string(data), f.proto)...)
	}
	return conns, nil
}

func scanProcInodes() map[string]procInfo {
	inodes := make(map[string]procInfo)
	procDirs, err := os.ReadDir("/proc")
	if err != nil {
		return inodes
	}
	for _, d := range procDirs {
		if !d.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}
		fdDir := filepath.Join("/proc", d.Name(), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}
		var name string
		for _, fd := range fds {
			target, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil {
				continue
			}
			if strings.HasPrefix(target, "socket:[") && strings.HasSuffix(target, "]") {
				inode := target[len("socket:[") : len(target)-1]
				if name == "" {
					if comm, err := os.ReadFile(filepath.Join("/proc", d.Name(), "comm")); err == nil {
						name = strings.TrimSpace(string(comm))
					}
				}
				inodes[inode] = procInfo{pid: pid, name: name}
			}
		}
	}
	return inodes
}
