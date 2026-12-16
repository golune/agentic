package tui

import (
	"image"

	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golune/agentic/internal/theme"
)

func TestCustomThemeRuntimeSwitchAndFramesArtwork(t *testing.T) {
	t.Cleanup(theme.ResetCustom)
	m, _ := model(t)
	dir := filepath.Join(filepath.Dir(m.cfg.Path()), "themes")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	body := `{
		"id": "runtime-test",
		"label": "Runtime Test",
		"palette": {"bg": "#010203", "fg": "#fafafa", "primary": "#11eeff", "accent": "#ff44cc"},
		"components": {
			"header": {"fg": "accent", "bold": true},
			"selected": {"fg": "bg", "bg": "primary", "bold": true},
			"footer": {"fg": "#8899aa"}
		},
		"effects": {"scanlines": true, "glow": false, "particles": false},
		"artwork": {"type": "frames", "frames": ["FRAME-ZERO", "FRAME-ONE"], "fps": 2, "color_cycle": true}
	}`
	if err := os.WriteFile(filepath.Join(dir, "runtime.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	m.command("theme", "runtime-test")
	if string(m.cfg.Config().Theme) != "runtime-test" {
		t.Fatalf("theme not switched: %s notice=%q", m.cfg.Config().Theme, m.notice)
	}
	if !m.styles[theme.ComponentHeader].Set || !m.styles[theme.ComponentSelected].Set || !m.effects.Scanlines || m.effects.Glow {
		t.Fatal("custom component/effect settings not applied")
	}
	if m.artwork == nil || m.artwork.Kind != "frames" {
		t.Fatal("custom artwork not applied")
	}
	m.motion.intro = false
	m.motion.t = 0
	if got := frame(t, m); !strings.Contains(got, "FRAME-ZERO") {
		t.Fatalf("first frame missing:\n%s", got)
	}
	m.motion.t = .6
	if got := frame(t, m); !strings.Contains(got, "FRAME-ONE") {
		t.Fatalf("second frame missing:\n%s", got)
	}
	// Theme switch is live and the palette is used immediately, without reload.
	if m.light || m.colors.BG == nil {
		t.Fatal("runtime palette missing")
	}
}

func TestFetchArtScalesWithTerminalLikeVocaloids(t *testing.T) {
	// The character artwork uses h = min(24, area height, width*3/8), w = h*8/3,
	// centered in the art pane. Fetch artwork must share that slot geometry.
	cases := []struct {
		area       image.Rectangle
		want       image.Rectangle
		wantActive bool
	}{
		{image.Rect(0, 0, 160, 40), image.Rect(48, 8, 112, 32), true},
		{image.Rect(2, 1, 82, 25), image.Rect(10, 1, 74, 25), true},
		{image.Rect(0, 0, 40, 15), image.Rect(0, 0, 40, 15), true},
		{image.Rect(4, 2, 20, 9), image.Rect(4, 2, 20, 8), true},
		{image.Rect(0, 0, 10, 4), image.Rectangle{}, false},
		{image.Rect(0, 0, 128, 4), image.Rectangle{}, false},
	}
	for _, tc := range cases {
		slot, ok := fetchArtSlot(tc.area)
		if ok != tc.wantActive || slot != tc.want {
			t.Fatalf("fetchArtSlot(%v) = %v, %v; want %v, %v", tc.area, slot, ok, tc.want, tc.wantActive)
		}
	}
}
