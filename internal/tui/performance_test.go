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

func BenchmarkDesktop(b *testing.B) {
	cfg, err := config.NewService(filepath.Join(b.TempDir(), "config.json"))
	if err != nil {
		b.Fatal(err)
	}
	m := NewModel(cfg, nil, "/work", nil, make(chan session.Request, 64))
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	a := active()
	a.Sessions[0].Desk.Chat = true
	many := session.Snapshot{Sessions: make([]session.Session, 1000)}
	for i := range many.Sessions {
		many.Sessions[i].Title = "Planning"
		many.Sessions[i].Desk.Opened = int64(i)
	}
	burst := session.Snapshot{Inbox: make([]session.Attention, 64)}
	for _, name := range []string{"dashboard", "collection", "stream", "inbox", "motion", "resize"} {
		b.Run(name, func(b *testing.B) {
			m.Update(session.Snapshot{})
			if name == "stream" {
				m.Update(a)
			}
			i := 0
			for b.Loop() {
				i++
				switch name {
				case "collection":
					m.Update(many)
				case "stream":
					v := a
					v.Messages = []session.Message{{Role: "Assistant", Text: "Streaming", ID: uint64(i)}}
					m.Update(v)
				case "inbox":
					m.Update(burst)
					m.inbox()
					m.resize()
				case "motion":
					m.motion.t += .08
					m.react("open")
				case "resize":
					m.Update(tea.WindowSizeMsg{Width: 80 + 40*(i%2), Height: 24 + i%4})
				}
				m.View()
				m.dialog = nil
			}
		})
	}
}
