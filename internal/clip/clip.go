// Package clip copies text or bytes to the system clipboard, using either
// native OS clipboard tools locally or the OSC 52 terminal escape sequence
// (which works transparently over SSH, tmux, and GNU screen).
package clip

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Method selects how clipboard data is delivered.
type Method string

const (
	// MethodAuto picks osc52 over SSH, or native locally with osc52 fallback.
	MethodAuto Method = "auto"
	// MethodOSC52 emits an OSC 52 terminal escape sequence.
	MethodOSC52 Method = "osc52"
	// MethodNative invokes the local OS clipboard tool (pbcopy, wl-copy, etc.).
	MethodNative Method = "native"
)

// Passthrough selects multiplexer DCS passthrough wrapping for OSC 52.
type Passthrough string

const (
	// PassthroughAuto detects tmux or GNU screen from environment variables.
	PassthroughAuto Passthrough = "auto"
	// PassthroughNone emits a bare OSC 52 sequence without wrapping.
	PassthroughNone Passthrough = "none"
	// PassthroughTmux wraps the OSC 52 sequence in a tmux DCS passthrough.
	PassthroughTmux Passthrough = "tmux"
	// PassthroughScreen wraps and chunks the OSC 52 sequence for GNU screen.
	PassthroughScreen Passthrough = "screen"
)

// OSC52SoftLimit is the traditional xterm/tmux raw-byte ceiling (~100 KB base64).
// Modern terminals (iTerm2, WezTerm, Kitty, Ghostty) accept larger payloads, so
// exceeding this limit emits a warning rather than failing.
const OSC52SoftLimit = 74994

// screenChunkSize is the base64 chunk length used for GNU screen DCS wrapping,
// well below screen's 768-byte DCS buffer limit.
const screenChunkSize = 76

// Options configures a Copy operation.
type Options struct {
	Method      Method
	Passthrough Passthrough
	Target      string // OSC 52 selection target; defaults to "c" (system clipboard).
	Trim        bool   // Trim trailing CR/LF characters before copying.

	// Optional hooks for testing; zero values use real OS/runtime functions.
	Getenv    func(string) string
	GOOS      string
	LookPath  func(string) (string, error)
	RunNative func(data []byte, backend *NativeBackend) error
}

// Result describes how a Copy operation completed.
type Result struct {
	Method  Method
	Backend string // e.g. "pbcopy", "wl-copy", "osc52", "osc52+tmux", "osc52+screen"
	Bytes   int
	Warning string
}

// ParseMethod validates a method flag value.
func ParseMethod(s string) (Method, error) {
	switch Method(strings.ToLower(strings.TrimSpace(s))) {
	case "", MethodAuto:
		return MethodAuto, nil
	case MethodOSC52:
		return MethodOSC52, nil
	case MethodNative:
		return MethodNative, nil
	default:
		return "", fmt.Errorf("invalid method %q (want auto, osc52, or native)", s)
	}
}

// ParsePassthrough validates a passthrough flag value.
func ParsePassthrough(s string) (Passthrough, error) {
	switch Passthrough(strings.ToLower(strings.TrimSpace(s))) {
	case "", PassthroughAuto:
		return PassthroughAuto, nil
	case PassthroughNone:
		return PassthroughNone, nil
	case PassthroughTmux:
		return PassthroughTmux, nil
	case PassthroughScreen:
		return PassthroughScreen, nil
	default:
		return "", fmt.Errorf("invalid passthrough %q (want auto, tmux, screen, or none)", s)
	}
}

// IsSSH reports whether the environment indicates an SSH session.
func IsSSH(getenv func(string) string) bool {
	if getenv == nil {
		getenv = os.Getenv
	}
	return getenv("SSH_TTY") != "" ||
		getenv("SSH_CONNECTION") != "" ||
		getenv("SSH_CLIENT") != ""
}

// DetectPassthrough infers whether the process is running inside tmux or GNU screen.
func DetectPassthrough(getenv func(string) string) Passthrough {
	if getenv == nil {
		getenv = os.Getenv
	}
	if getenv("TMUX") != "" {
		return PassthroughTmux
	}
	if getenv("STY") != "" || strings.HasPrefix(getenv("TERM"), "screen") {
		return PassthroughScreen
	}
	return PassthroughNone
}

// TrimTrailingNewlines removes trailing '\r' and '\n' bytes from data.
func TrimTrailingNewlines(data []byte) []byte {
	end := len(data)
	for end > 0 && (data[end-1] == '\n' || data[end-1] == '\r') {
		end--
	}
	return data[:end]
}

// ValidateTarget checks that target contains only valid OSC 52 selection codes
// (c, p, q, s, or 0-7). Empty target defaults to "c".
func ValidateTarget(target string) (string, error) {
	if target == "" {
		return "c", nil
	}
	for _, r := range target {
		switch r {
		case 'c', 'p', 'q', 's', '0', '1', '2', '3', '4', '5', '6', '7':
		default:
			return "", fmt.Errorf("invalid OSC 52 target %q (allowed characters: c, p, q, s, 0-7)", target)
		}
	}
	return target, nil
}

// EncodeOSC52 encodes data into an OSC 52 escape sequence, optionally wrapped
// for tmux or GNU screen DCS passthrough.
func EncodeOSC52(data []byte, target string, pt Passthrough) ([]byte, error) {
	t, err := ValidateTarget(target)
	if err != nil {
		return nil, err
	}

	encoded := base64.StdEncoding.EncodeToString(data)

	switch pt {
	case "", PassthroughNone:
		return []byte(fmt.Sprintf("\x1b]52;%s;%s\x07", t, encoded)), nil

	case PassthroughTmux:
		// tmux DCS passthrough requires doubling ESC inside the payload.
		return []byte(fmt.Sprintf("\x1bPtmux;\x1b\x1b]52;%s;%s\x07\x1b\\", t, encoded)), nil

	case PassthroughScreen:
		var sb strings.Builder
		sb.Grow(len(encoded) + 32 + (len(encoded)/screenChunkSize)*4)
		sb.WriteString("\x1bP\x1b]52;")
		sb.WriteString(t)
		sb.WriteByte(';')
		for i := 0; i < len(encoded); i += screenChunkSize {
			if i > 0 {
				sb.WriteString("\x1b\\\x1bP")
			}
			end := i + screenChunkSize
			if end > len(encoded) {
				end = len(encoded)
			}
			sb.WriteString(encoded[i:end])
		}
		sb.WriteString("\x07\x1b\\")
		return []byte(sb.String()), nil

	default:
		return nil, fmt.Errorf("unsupported passthrough mode %q", pt)
	}
}

// Copy delivers data to the clipboard according to opts. When OSC 52 is used,
// the escape sequence is written to w.
func Copy(w io.Writer, data []byte, opts Options) (Result, error) {
	if opts.Trim {
		data = TrimTrailingNewlines(data)
	}

	getenv := opts.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	goos := opts.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	lookPath := opts.LookPath
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	runNative := opts.RunNative
	if runNative == nil {
		runNative = copyNative
	}

	method := opts.Method
	if method == "" {
		method = MethodAuto
	}

	switch method {
	case MethodAuto:
		if !IsSSH(getenv) {
			if backend, err := findNativeBackend(goos, getenv, lookPath); err == nil {
				if err := runNative(data, backend); err != nil {
					return Result{}, err
				}
				return Result{
					Method:  MethodNative,
					Backend: backend.Name,
					Bytes:   len(data),
				}, nil
			}
		}
		return writeOSC52(w, data, opts.Target, opts.Passthrough, getenv)

	case MethodNative:
		backend, err := findNativeBackend(goos, getenv, lookPath)
		if err != nil {
			return Result{}, err
		}
		if err := runNative(data, backend); err != nil {
			return Result{}, err
		}
		return Result{
			Method:  MethodNative,
			Backend: backend.Name,
			Bytes:   len(data),
		}, nil

	case MethodOSC52:
		return writeOSC52(w, data, opts.Target, opts.Passthrough, getenv)

	default:
		return Result{}, fmt.Errorf("invalid method %q (want auto, osc52, or native)", method)
	}
}

func writeOSC52(w io.Writer, data []byte, target string, pt Passthrough, getenv func(string) string) (Result, error) {
	if pt == "" || pt == PassthroughAuto {
		pt = DetectPassthrough(getenv)
	}

	seq, err := EncodeOSC52(data, target, pt)
	if err != nil {
		return Result{}, err
	}

	if _, err := w.Write(seq); err != nil {
		return Result{}, fmt.Errorf("write OSC 52 sequence: %w", err)
	}

	backend := "osc52"
	if pt != PassthroughNone {
		backend = "osc52+" + string(pt)
	}

	var warning string
	if len(data) > OSC52SoftLimit {
		warning = fmt.Sprintf(
			"payload is %s; some terminals or tmux limit OSC 52 to ~75 KB",
			FormatBytes(len(data)),
		)
	}

	return Result{
		Method:  MethodOSC52,
		Backend: backend,
		Bytes:   len(data),
		Warning: warning,
	}, nil
}

// FormatBytes formats a byte count in a short human-readable form.
func FormatBytes(n int) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
}
