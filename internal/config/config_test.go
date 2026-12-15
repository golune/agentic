package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	c := DefaultConfig()
	if c.Theme != ThemeMiku {
		t.Fatalf("expected miku theme, got %s", c.Theme)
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
	if len(themes) < 5 {
		t.Fatalf("expected at least 5 themes, got %d", len(themes))
	}
}

func TestOrchestrationConfigMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agentic.json")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"version":1,"rounds":2,"global_prompt":"use tests"}`)
	s, err := NewService(path)
	if err != nil {
		t.Fatal(err)
	}
	if c := s.Config(); c.Defaults.Context != 12288 || c.Defaults.Mode != "collaborative" || c.Rounds != 2 || c.Duration != 850 {
		t.Fatal("incompatible legacy settings")
	}
	write(`{"room_defaults":{"mode":"parallel","concurrent":2,"retain":5}}`)
	if err := s.Load(); err != nil {
		t.Fatal(err)
	}
	before := *s.Config()
	if before.Defaults.Concurrent != 2 || before.Defaults.Retain != 5 || before.Defaults.Timeout != 300 {
		t.Fatal(before)
	}
	for _, bad := range []string{`{"room_defaults":{"mode":"random"}}`, `{"room_defaults":{"context":-1}}`, `{"room_defaults":{"turns":0}}`, `{"motion_ms":-5}`} {
		write(bad)
		if s.Load() == nil || *s.Config() != before {
			t.Fatalf("accepted or partially applied %s", bad)
		}
	}
}
