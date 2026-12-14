package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	c := DefaultConfig()
	if c.Theme != ThemeDark {
		t.Fatalf("expected dark theme, got %s", c.Theme)
	}
	if c.OutputBufferMaxLines != 10000 {
		t.Fatalf("expected 10000 buffer lines, got %d", c.OutputBufferMaxLines)
	}
	home, _ := os.UserHomeDir()
	expected := filepath.Join(home, ".local", "state", "agentic", "run")
	if c.SocketDir != expected {
		t.Fatalf("expected socket dir %s, got %s", expected, c.SocketDir)
	}
}

func TestSetTheme(t *testing.T) {
	s := &Service{config: DefaultConfig()}
	if err := s.SetTheme(ThemeLight); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Config().Theme != ThemeLight {
		t.Fatalf("expected light theme, got %s", s.Config().Theme)
	}
	if err := s.SetTheme("neon"); err == nil {
		t.Fatal("expected error for unknown theme")
	}
	// theme must remain unchanged after a failed set.
	if s.Config().Theme != ThemeLight {
		t.Fatalf("theme should be unchanged, got %s", s.Config().Theme)
	}
}

func TestAllThemes(t *testing.T) {
	themes := AllThemes()
	if len(themes) < 3 {
		t.Fatalf("expected at least 3 themes, got %d", len(themes))
	}
}
