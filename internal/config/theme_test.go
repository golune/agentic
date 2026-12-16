package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/golune/agentic/internal/theme"
)

func TestDefaultThemeIsMatte(t *testing.T) {
	if cfg := DefaultConfig(); cfg.Theme != ThemeMatte {
		t.Fatalf("default theme = %q, want %q", cfg.Theme, ThemeMatte)
	}
	if _, err := NewService(filepath.Join(t.TempDir(), "empty.json")); err != nil {
		t.Fatal(err)
	}
	for _, d := range theme.Builtins() {
		if d.ID == "ricer" {
			t.Fatal("ricer must not be a built-in theme")
		}
	}
}

func TestCustomThemeDiscoveryAndFallback(t *testing.T) {
	t.Cleanup(theme.ResetCustom)
	dir := t.TempDir()
	path := filepath.Join(dir, "agentic.json")
	themes := filepath.Join(dir, "themes")
	if err := os.MkdirAll(themes, 0o700); err != nil {
		t.Fatal(err)
	}
	themeFile := filepath.Join(themes, "custom-one.json")
	if err := os.WriteFile(themeFile, []byte(`{"id":"custom-one","label":"Custom One","palette":{"bg":"#000000","fg":"#ffffff","primary":"#ff00aa"},"artwork":{"type":"frames","frames":["A","B"]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version":1,"theme":"custom-one"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := NewService(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Config().Theme != "custom-one" || s.ThemeDir() != themes {
		t.Fatalf("custom theme not loaded: %s dir=%s", s.Config().Theme, s.ThemeDir())
	}
	if err := s.SetTheme("custom-one"); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	// Runtime reload sees a newly added file without restarting the service.
	second := filepath.Join(themes, "second.JSON")
	if err := os.WriteFile(second, []byte(`{"id":"second","palette":{"bg":"#111111","fg":"#eeeeee","primary":"#00ffcc"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ids, err := s.ReloadThemes()
	if err != nil || len(ids) != 2 {
		t.Fatalf("reload = %v, %v", ids, err)
	}
	if err := s.SetTheme("second"); err != nil {
		t.Fatal(err)
	}
	// A deleted user theme falls back to Matte on the next start.
	if err := os.RemoveAll(themes); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version":1,"theme":"custom-one"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err = NewService(path)
	if err != nil {
		t.Fatal(err)
	}
	if s.Config().Theme != ThemeMatte {
		t.Fatalf("missing theme should fall back to dark, got %s", s.Config().Theme)
	}
}

func TestExplicitThemePreserved(t *testing.T) {
	for _, d := range theme.Builtins() {
		path := filepath.Join(t.TempDir(), "agentic.json")
		if err := os.WriteFile(path, []byte(`{"version":1,"theme":"`+string(d.ID)+`"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		s, err := NewService(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(s.Config().Theme) != string(d.ID) {
			t.Fatalf("configured %q, loaded %q", d.ID, s.Config().Theme)
		}
	}
}

func TestRetiredThemes(t *testing.T) {
	for _, id := range []string{"dark", "light", "charm", "system", "candy", "midnight", "daylight"} {
		path := filepath.Join(t.TempDir(), "agentic.json")
		if err := os.WriteFile(path, []byte(`{"version":1,"theme":"`+id+`"}`), 0600); err != nil {
			t.Fatal(err)
		}
		s, err := NewService(path)
		if err != nil || s.Config().Theme != ThemeMatte || s.MigratedTheme != id {
			t.Fatalf("%s: %v", id, err)
		}
	}
}
