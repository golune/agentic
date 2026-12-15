package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/theme"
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

func TestSystemThemeShowsAnimatedFetchArtwork(t *testing.T) {
	t.Setenv("AGENTIC_DISTRO", "ubuntu")
	m, _ := model(t)
	m.command("theme", "system")
	if m.artwork == nil || m.artwork.Kind != "fetch" || m.character != nil {
		t.Fatalf("system artwork not active: %+v %+v", m.artwork, m.character)
	}
	if !strings.Contains(theme.Lookup(theme.System).Label, "Ubuntu") {
		t.Fatal("system theme did not detect Ubuntu")
	}
	m.motion.intro = false
	m.motion.t = 0
	first := frame(t, m)
	m.motion.t = .7
	second := frame(t, m)
	if first == second {
		t.Fatal("system fetch artwork frame did not change")
	}
	for _, dim := range [][2]int{{128, 34}, {96, 24}, {72, 17}, {46, 12}, {16, 7}} {
		m.Update(tea.WindowSizeMsg{Width: dim[0], Height: dim[1]})
		frame(t, m)
	}
}
