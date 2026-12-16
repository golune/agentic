package tui

import (
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
)

func TestThemeWorkspace(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("AGENTIC_ASCII", "0")
	for _, d := range theme.Builtins() {
		t.Run(string(d.ID), func(t *testing.T) {
			m, _ := model(t)
			defer m.Close()
			m.cwd = "/work/agentic"
			m.cfg.Config().Theme = d.ID
			m.cfg.Config().ReducedMotion = true
			m.theme()
			m.Update(session.Snapshot{Sessions: []session.Session{
				{ID: "a", Title: "Review release notes", Desk: session.Workspace{Accent: "Teal", Pinned: true, Completed: 3}},
				{ID: "b", Title: "Keyboard navigation", Desk: session.Workspace{Accent: "Orange", Completed: 5}},
			}})
			for _, size := range [][2]int{{132, 32}, {118, 24}, {117, 24}, {96, 24}, {86, 19}, {72, 17}, {52, 15}, {23, 9}} {
				w, h := size[0], size[1]
				m.Update(tea.WindowSizeMsg{Width: w, Height: h})
				got := frame(t, m)
				if os.Getenv("AGENTIC_CAPTURE") == "1" && d.Character != nil && (w == 132 || w == 96) {
					name := string(d.ID)
					if w == 96 {
						name += "-compact"
					}
					captureSVG(t, m, name)
				}
				if w >= 72 {
					for _, s := range []string{"Workspace", "AgenticChat", "Overview", "Working", "Review", "Completed", "Start a session"} {
						if !strings.Contains(got, s) {
							t.Fatalf("missing %s at %d\n%s", s, w, got)
						}
					}
					for i, op := range []string{"library", "inbox", "stats"} {
						r := m.layout.overview
						if m.controlsAt(r.Min.X+i*r.Dx()/3, 4) != op {
							t.Fatalf("card %d at %d", i, w)
						}
					}
					if m.controlsAt(21, 0) != "chat" || m.controlsAt(38, 0) != "library" {
						t.Fatal("toolbar")
					}
				}
				if w >= 86 && (!strings.Contains(got, "Pinned & recent") || m.controlsAt(3, 6) != "inbox") {
					t.Fatal(got)
				}
				art := m.layout.artwork
				if !art.Empty() && (art.Overlaps(m.layout.overview) || art.Overlaps(m.layout.home) || art.Overlaps(m.layout.editor)) {
					t.Fatal("art overlaps controls")
				}
				if d.Character != nil && w >= 72 {
					if art.Empty() || !strings.ContainsAny(got, "▀▄") {
						t.Fatalf("missing artwork at %d", w)
					}
					if m.controlsAt(art.Min.X, 4) != "" {
						t.Fatal("art activates control")
					}
				}
				if w < 72 && !art.Empty() {
					t.Fatal("art in narrow mode")
				}
			}
			m.cfg.Config().HideArt = true
			m.cfg.Config().ReducedMotion = false
			m.Update(tea.WindowSizeMsg{Width: 132, Height: 32})
			m.motion.t = 10
			if !m.layout.artwork.Empty() || m.layout.home.Max.X != 129 || m.needsFrame(2) {
				t.Fatal("hidden art reserved space or kept clock awake")
			}
		})
	}
}
