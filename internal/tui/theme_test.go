package tui

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/config"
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

func TestSystemThemePollsTerminalColorscheme(t *testing.T) {
	t.Cleanup(theme.ResetTerminalScheme)
	theme.ResetTerminalScheme()
	t.Setenv("AGENTIC_DISTRO", "ubuntu")
	m, _ := model(t)
	m.command("theme", "system")
	if !m.colorPolling {
		t.Fatal("system theme did not start colorscheme polling")
	}
	lightBG := color.RGBA{0xf4, 0xf0, 0xe6, 255}
	lightFG := color.RGBA{0x24, 0x28, 0x34, 255}
	cursor := color.RGBA{0xd8, 0x5a, 0x2a, 255}
	m.Update(tea.BackgroundColorMsg{Color: lightBG})
	m.Update(tea.ForegroundColorMsg{Color: lightFG})
	m.Update(tea.CursorColorMsg{Color: cursor})
	if m.colors.BG != lightBG || m.colors.FG != lightFG {
		t.Fatalf("system palette did not follow polled colors: bg=%v fg=%v", m.colors.BG, m.colors.FG)
	}
	if !m.light {
		t.Fatal("light terminal colorscheme did not switch the theme to light")
	}
	if len(m.artwork.Colors) < 2 || len(m.artwork.Colors) != 3 {
		t.Fatalf("logo gradient = %v", m.artwork.Colors)
	}
	r, g, b, _ := m.artwork.Colors[0].RGBA()
	cr, cg, cb, _ := lightFG.RGBA()
	if r != cr || g != cg || b != cb {
		t.Fatal("logo gradient did not start from the polled terminal foreground")
	}
	// A later poll response refreshes the active System theme in place.
	darkBG := color.RGBA{0x0b, 0x10, 0x18, 255}
	darkFG := color.RGBA{0xe2, 0xea, 0xf6, 255}
	m.Update(tea.BackgroundColorMsg{Color: darkBG})
	m.Update(tea.ForegroundColorMsg{Color: darkFG})
	if m.light || m.colors.BG != darkBG || m.colors.FG != darkFG {
		t.Fatal("dark colorscheme change not applied")
	}
	if got := m.View(); !strings.Contains(got.Content, "\x1b[") {
		t.Fatal("refreshed theme did not render styled content")
	}
	// Leaving the System theme stops the polling loop.
	m.command("theme", "dark")
	if m.cfg.Config().Theme != config.ThemeDark {
		t.Fatalf("theme = %q", m.cfg.Config().Theme)
	}
	if cmd := m.pollTerminalColors(); cmd != nil || m.colorPolling {
		t.Fatal("colorscheme polling continued after leaving System")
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
