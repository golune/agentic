package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/config"
	"github.com/golune/agentic/internal/session"
	"path/filepath"
	"runtime"
	"testing"
)

func BenchmarkWorkspace(b *testing.B) {
	cfg, err := config.NewService(filepath.Join(b.TempDir(), "config.json"))
	if err != nil {
		b.Fatal(err)
	}
	m := NewModel(cfg, nil, "/work", nil, make(chan session.Request, 32))
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	a := active()
	room := session.Snapshot{Active: "r", Rooms: []session.Session{{ID: "r", Shared: true, Title: "Test"}}}
	term := session.Snapshot{Active: "p", RoomID: "r", Terminal: &session.Session{ID: "p", AgentID: "codex", PID: 1, Title: "Shell"}, Rooms: room.Rooms}
	m.Update(a)
	b.Run("render", func(b *testing.B) {
		for b.Loop() {
			m.View()
		}
		b.ReportMetric(float64(runtime.NumGoroutine()), "goroutines")
	})
	for _, pair := range []struct {
		name     string
		from, to session.Snapshot
	}{{"switch", a, room}, {"terminal", room, term}} {
		b.Run(pair.name, func(b *testing.B) {
			for b.Loop() {
				m.Update(pair.from)
				m.View()
				m.Update(pair.to)
				m.View()
			}
		})
	}
}
