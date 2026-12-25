//go:build !linux && !darwin && !windows

package ports

import "fmt"

func listPlatform() ([]Entry, error) {
	return nil, fmt.Errorf("listening port inspection is not supported on this platform")
}

func listConnsPlatform() ([]Conn, error) {
	return nil, fmt.Errorf("port connection statistics are not supported on this platform")
}
