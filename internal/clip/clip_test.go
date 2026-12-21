package clip

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func lookPathSet(bins ...string) func(string) (string, error) {
	allowed := make(map[string]bool, len(bins))
	for _, b := range bins {
		allowed[b] = true
	}
	return func(name string) (string, error) {
		if allowed[name] {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
}

func TestEncodeOSC52Plain(t *testing.T) {
	seq, err := EncodeOSC52([]byte("hello 世界"), "", PassthroughNone)
	if err != nil {
		t.Fatalf("EncodeOSC52 failed: %v", err)
	}
	want := "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("hello 世界")) + "\x07"
	if string(seq) != want {
		t.Fatalf("got %q, want %q", string(seq), want)
	}
}

func TestEncodeOSC52CustomTarget(t *testing.T) {
	seq, err := EncodeOSC52([]byte("abc"), "p", PassthroughNone)
	if err != nil {
		t.Fatalf("EncodeOSC52 failed: %v", err)
	}
	want := "\x1b]52;p;YWJj\x07"
	if string(seq) != want {
		t.Fatalf("got %q, want %q", string(seq), want)
	}
}

func TestEncodeOSC52InvalidTarget(t *testing.T) {
	if _, err := EncodeOSC52([]byte("abc"), "x", PassthroughNone); err == nil {
		t.Fatal("expected error for invalid target 'x', got nil")
	}
}

func TestEncodeOSC52EmptyData(t *testing.T) {
	seq, err := EncodeOSC52(nil, "c", PassthroughNone)
	if err != nil {
		t.Fatalf("EncodeOSC52 failed: %v", err)
	}
	want := "\x1b]52;c;\x07"
	if string(seq) != want {
		t.Fatalf("got %q, want %q", string(seq), want)
	}
}

func TestEncodeOSC52Tmux(t *testing.T) {
	seq, err := EncodeOSC52([]byte("abc"), "c", PassthroughTmux)
	if err != nil {
		t.Fatalf("EncodeOSC52 failed: %v", err)
	}
	want := "\x1bPtmux;\x1b\x1b]52;c;YWJj\x07\x1b\\"
	if string(seq) != want {
		t.Fatalf("got %q, want %q", string(seq), want)
	}
}

func TestEncodeOSC52ScreenChunking(t *testing.T) {
	// 120 raw bytes -> 160 base64 chars -> 3 chunks (76 + 76 + 8)
	raw := bytes.Repeat([]byte("a"), 120)
	seq, err := EncodeOSC52(raw, "c", PassthroughScreen)
	if err != nil {
		t.Fatalf("EncodeOSC52 failed: %v", err)
	}
	s := string(seq)
	if !strings.HasPrefix(s, "\x1bP\x1b]52;c;") {
		t.Fatalf("missing screen DCS prefix: %q", s[:20])
	}
	if !strings.HasSuffix(s, "\x07\x1b\\") {
		t.Fatalf("missing screen DCS suffix: %q", s[len(s)-10:])
	}
	// Expect 2 chunk separators for 3 chunks.
	if got := strings.Count(s, "\x1b\\\x1bP"); got != 2 {
		t.Fatalf("expected 2 chunk boundaries, got %d", got)
	}
}

func TestTrimTrailingNewlines(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"hello\n", "hello"},
		{"hello\r\n", "hello"},
		{"hello\n\n\r\n", "hello"},
		{"a\nb\n", "a\nb"},
		{"no-newline", "no-newline"},
		{"\n\n", ""},
	}
	for _, tc := range cases {
		got := string(TrimTrailingNewlines([]byte(tc.in)))
		if got != tc.want {
			t.Errorf("TrimTrailingNewlines(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestIsSSHAndDetectPassthrough(t *testing.T) {
	if IsSSH(envMap(nil)) {
		t.Error("expected IsSSH=false for empty env")
	}
	if !IsSSH(envMap(map[string]string{"SSH_CONNECTION": "1.2.3.4 5555 5.6.7.8 22"})) {
		t.Error("expected IsSSH=true when SSH_CONNECTION is set")
	}
	if !IsSSH(envMap(map[string]string{"SSH_TTY": "/dev/pts/0"})) {
		t.Error("expected IsSSH=true when SSH_TTY is set")
	}

	if got := DetectPassthrough(envMap(nil)); got != PassthroughNone {
		t.Errorf("got %q, want none", got)
	}
	if got := DetectPassthrough(envMap(map[string]string{"TMUX": "/tmp/tmux-1000/default,123,0"})); got != PassthroughTmux {
		t.Errorf("got %q, want tmux", got)
	}
	if got := DetectPassthrough(envMap(map[string]string{"STY": "1234.pts-0.host"})); got != PassthroughScreen {
		t.Errorf("got %q, want screen", got)
	}
	if got := DetectPassthrough(envMap(map[string]string{"TERM": "screen-256color"})); got != PassthroughScreen {
		t.Errorf("got %q, want screen", got)
	}
}

func TestFindNativeBackend(t *testing.T) {
	b, err := findNativeBackend("darwin", envMap(nil), lookPathSet("pbcopy"))
	if err != nil || b.Name != "pbcopy" {
		t.Fatalf("darwin: got (%v, %v), want pbcopy", b, err)
	}

	b, err = findNativeBackend("linux", envMap(map[string]string{"WAYLAND_DISPLAY": "wayland-0"}), lookPathSet("wl-copy", "xclip"))
	if err != nil || b.Name != "wl-copy" {
		t.Fatalf("linux wayland: got (%v, %v), want wl-copy", b, err)
	}

	b, err = findNativeBackend("linux", envMap(map[string]string{"DISPLAY": ":0"}), lookPathSet("xclip"))
	if err != nil || b.Name != "xclip" {
		t.Fatalf("linux x11: got (%v, %v), want xclip", b, err)
	}

	b, err = findNativeBackend("linux", envMap(map[string]string{"WSL_DISTRO_NAME": "Ubuntu"}), lookPathSet("clip.exe"))
	if err != nil || b.Name != "clip.exe" {
		t.Fatalf("wsl: got (%v, %v), want clip.exe", b, err)
	}

	if _, err := findNativeBackend("linux", envMap(nil), lookPathSet()); err == nil {
		t.Fatal("headless linux: expected error when no native tool is available")
	}
}

func TestCopyAutoDispatch(t *testing.T) {
	t.Run("SSH uses OSC 52 even if native exists", func(t *testing.T) {
		var out bytes.Buffer
		res, err := Copy(&out, []byte("secret\n"), Options{
			Method:   MethodAuto,
			Trim:     true,
			Getenv:   envMap(map[string]string{"SSH_TTY": "/dev/pts/1", "TMUX": "/tmp/tmux"}),
			GOOS:     "darwin",
			LookPath: lookPathSet("pbcopy"),
		})
		if err != nil {
			t.Fatalf("Copy failed: %v", err)
		}
		if res.Method != MethodOSC52 || res.Backend != "osc52+tmux" || res.Bytes != 6 {
			t.Fatalf("unexpected result: %+v", res)
		}
		want := "\x1bPtmux;\x1b\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte("secret")) + "\x07\x1b\\"
		if out.String() != want {
			t.Fatalf("got %q, want %q", out.String(), want)
		}
	})

	t.Run("Local uses native when available", func(t *testing.T) {
		var out bytes.Buffer
		var copied []byte
		res, err := Copy(&out, []byte("local-data"), Options{
			Method:   MethodAuto,
			Getenv:   envMap(nil),
			GOOS:     "darwin",
			LookPath: lookPathSet("pbcopy"),
			RunNative: func(data []byte, backend *NativeBackend) error {
				copied = append([]byte(nil), data...)
				return nil
			},
		})
		if err != nil {
			t.Fatalf("Copy failed: %v", err)
		}
		if res.Method != MethodNative || res.Backend != "pbcopy" || string(copied) != "local-data" {
			t.Fatalf("unexpected result: %+v, copied=%q", res, string(copied))
		}
		if out.Len() != 0 {
			t.Fatalf("expected no OSC 52 output when using native, got %q", out.String())
		}
	})

	t.Run("Local headless falls back to OSC 52", func(t *testing.T) {
		var out bytes.Buffer
		res, err := Copy(&out, []byte("hi"), Options{
			Method:   MethodAuto,
			Getenv:   envMap(nil),
			GOOS:     "linux",
			LookPath: lookPathSet(),
		})
		if err != nil {
			t.Fatalf("Copy failed: %v", err)
		}
		if res.Method != MethodOSC52 || res.Backend != "osc52" {
			t.Fatalf("unexpected result: %+v", res)
		}
	})

	t.Run("Large OSC 52 payload sets warning", func(t *testing.T) {
		var out bytes.Buffer
		big := bytes.Repeat([]byte("x"), OSC52SoftLimit+100)
		res, err := Copy(&out, big, Options{
			Method: MethodOSC52,
			Getenv: envMap(nil),
		})
		if err != nil {
			t.Fatalf("Copy failed: %v", err)
		}
		if res.Warning == "" {
			t.Fatal("expected size warning for large OSC 52 payload")
		}
	})
}

func TestParseFlags(t *testing.T) {
	if _, err := ParseMethod("bogus"); err == nil {
		t.Error("expected error for invalid method")
	}
	if _, err := ParsePassthrough("bogus"); err == nil {
		t.Error("expected error for invalid passthrough")
	}
}
