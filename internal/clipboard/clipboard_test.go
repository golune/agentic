package clipboard

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBackend(t *testing.T) {
	t.Setenv("SSH_CONNECTION", "remote")
	if Backend("auto") != "osc52" || Backend("xsel") != "xsel" {
		t.Fatal("SSH/override")
	}
	t.Setenv("SSH_CONNECTION", "")
	t.Setenv("SSH_TTY", "")
	if runtime.GOOS != "linux" {
		return
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("WAYLAND_DISPLAY", "test")
	t.Setenv("DISPLAY", ":1")
	if Backend("auto") != "osc52" {
		t.Fatal("missing OSC fallback")
	}
	for _, name := range []string{"xsel", "xclip", "wl-copy"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
			t.Fatal(err)
		}
		if Backend("auto") != name {
			t.Fatal(Backend("auto"), name)
		}
		if Write(name, "x") == nil {
			t.Fatal("missing failure")
		}
	}
	if Write("echo", "test") == nil || Write("wl-copy", "") == nil {
		t.Fatal("invalid write accepted")
	}
}
