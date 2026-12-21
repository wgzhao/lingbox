package clip

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
)

// NativeBackend describes a local OS clipboard command.
type NativeBackend struct {
	Name string
	Args []string
}

// findNativeBackend locates an available native clipboard command for goos.
func findNativeBackend(goos string, getenv func(string) string, lookPath func(string) (string, error)) (*NativeBackend, error) {
	var candidates []NativeBackend

	switch goos {
	case "darwin":
		candidates = []NativeBackend{
			{Name: "pbcopy"},
		}
	case "windows":
		candidates = []NativeBackend{
			{Name: "clip.exe"},
			{Name: "clip"},
		}
	default:
		// Wayland first when WAYLAND_DISPLAY is active.
		if getenv("WAYLAND_DISPLAY") != "" {
			candidates = append(candidates, NativeBackend{Name: "wl-copy"})
		}
		// X11 clipboard tools when DISPLAY is set.
		if getenv("DISPLAY") != "" {
			candidates = append(candidates,
				NativeBackend{Name: "xclip", Args: []string{"-selection", "clipboard"}},
				NativeBackend{Name: "xsel", Args: []string{"--clipboard", "--input"}},
			)
		}
		// WSL bridge to Windows clipboard.
		if getenv("WSL_DISTRO_NAME") != "" || getenv("WSL_INTEROP") != "" {
			candidates = append(candidates, NativeBackend{Name: "clip.exe"})
		}
	}

	for i := range candidates {
		if _, err := lookPath(candidates[i].Name); err == nil {
			b := candidates[i]
			return &b, nil
		}
	}

	return nil, errors.New("no native clipboard utility found (try --method osc52)")
}

func copyNative(data []byte, backend *NativeBackend) error {
	cmd := exec.Command(backend.Name, backend.Args...)
	cmd.Stdin = bytes.NewReader(data)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := stderr.String()
		if msg != "" {
			return fmt.Errorf("%s failed: %w (%s)", backend.Name, err, msg)
		}
		return fmt.Errorf("%s failed: %w", backend.Name, err)
	}
	return nil
}
