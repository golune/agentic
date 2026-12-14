package style

import (
	"testing"
)

func TestPaletteFor(t *testing.T) {
	if PaletteFor("dark")[TokenBg] != Dark[TokenBg] {
		t.Fatal("expected dark palette")
	}
	if PaletteFor("unknown")[TokenBg] != Dark[TokenBg] {
		t.Fatal("expected fallback to dark for unknown theme")
	}
	if len(All) < 3 {
		t.Fatalf("expected at least 3 palettes, got %d", len(All))
	}
}

func TestNewStyles(t *testing.T) {
	s := NewStyles(Dark)
	if s == nil {
		t.Fatal("expected non-nil styles")
	}
	_ = s.Primary
	_ = s.Error
}
