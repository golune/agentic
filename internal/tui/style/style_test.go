package style

import "testing"

func TestPaletteFor(t *testing.T) {
	if PaletteFor("unknown") != PaletteFor("dark") || PaletteFor("dark") == PaletteFor("light") {
		t.Fatal("palette fallback")
	}
}
