// Package clipboard writes a completed selection to a platform clipboard.
// OSC 52 is handled by the active Bubble Tea renderer.
package clipboard

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

func Backend(b string) string {
	if b != "auto" {
		return b
	}
	if os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_TTY") != "" {
		return "osc52"
	}
	switch runtime.GOOS {
	case "darwin":
		return "pbcopy"
	case "windows":
		return "clip.exe"
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		if _, err := exec.LookPath("wl-copy"); err == nil {
			return "wl-copy"
		}
	}
	if os.Getenv("DISPLAY") != "" {
		for _, cmd := range []string{"xclip", "xsel"} {
			if _, err := exec.LookPath(cmd); err == nil {
				return cmd
			}
		}
	}
	return "osc52"
}

func Write(backend, text string) error {
	if text == "" {
		return errors.New("empty selection")
	}
	var args []string
	switch backend {
	case "wl-copy":
		args = []string{"--type", "text/plain;charset=utf-8"}
	case "xclip":
		args = []string{"-selection", "clipboard", "-in"}
	case "xsel":
		args = []string{"--clipboard", "--input"}
	case "pbcopy", "clip.exe":
	default:
		return errors.New("unsupported clipboard backend")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, backend, args...)
	cmd.Stdin = strings.NewReader(text)
	cmd.WaitDelay = 500 * time.Millisecond
	return cmd.Run()
}
