package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/session"
)

func TestContextRemoval(t *testing.T) {
	m, out := model(t)
	v := active()
	m.Update(v)
	m.Update(tea.MouseClickMsg{Button: tea.MouseRight, X: 3, Y: 7})
	if m.dialog == nil || !strings.Contains(m.dialog.title, "B") {
		t.Fatal(frame(t, m))
	}
	typeText(m, "remove")
	press(m, tea.KeyEnter)
	if m.dialog == nil || len(out) != 0 {
		t.Fatal("confirmation missing")
	}
	v.Sessions[0], v.Sessions[1] = v.Sessions[1], v.Sessions[0]
	m.Update(v)
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if len(out) != 1 {
		t.Fatal("wrong requests", len(out))
	}
	if q := <-out; q.Op != "forget" || q.ID != "2" {
		t.Fatal(q)
	}
}
func TestUsageDashboard(t *testing.T) {
	m, _ := model(t)
	v := workspace()
	v.Rooms[0].Members[0].Tokens = 99
	m.Update(v)
	m.command("status", "")
	a := &v.Rooms[0].Members[1]
	n := 25.0
	a.Limits.Primary = session.LimitWindow{UsedPercent: &n}
	a.Used, a.Window = 1024, 2048
	m.Update(v)
	for _, want := range []string{"Last turn tokens   99", "75% left", "50%", "Usage unavailable"} {
		if !strings.Contains(m.dialog.review, want) {
			t.Fatal(m.dialog.review)
		}
	}
}

func TestThemedTerminalPrompt(t *testing.T) {
	m, out := model(t)
	v := active()
	v.Sessions[0].AgentID = "freebuff"
	v.Sessions[0].Untitled = true
	v.PromptTicket = "ticket"
	v.Lines = []string{"\x1b[32mready\x1b[0m \x1b[38;2;255;0;0merror\x1b[0m"}
	for _, id := range []string{"matte", "system", "miku"} {
		m.command("theme", id)
		m.Update(v)
		frame(t, m)
		r := m.layout.chat
		line := m.renderer.last.Lines[r.Min.Y]
		if line[r.Min.X].Style.Fg != m.colors.Success || line[r.Min.X+6].Style.Fg != m.colors.Error {
			t.Fatalf("%s palette mapping", id)
		}
	}
	for len(out) > 0 {
		<-out
	}
	press(m, tea.KeyF8)
	typeText(m, "check release")
	press(m, tea.KeyEnter)
	if m.dialog == nil || m.dialog.review != "check release" || len(out) != 0 {
		t.Fatal("unreviewed text")
	}
	press(m, tea.KeyEnter)
	if len(out) != 1 {
		t.Fatal(len(out))
	}
	q := <-out
	if q.Token != "ticket" || q.Op != "prompt" || q.Text != "check release" || q.ID != "1" {
		t.Fatal(q)
	}
}

func TestRoomSectionActions(t *testing.T) {
	m, out := model(t)
	v := workspace()
	v.Sessions = active().Sessions
	m.Update(v)
	m.Update(tea.MouseClickMsg{X: 3, Y: 9, Button: tea.MouseRight})
	if m.dialog != nil {
		t.Fatal("heading should not target a session")
	}
	m.Update(tea.MouseClickMsg{X: 3, Y: 10, Button: tea.MouseRight})
	if m.dialog == nil || !strings.Contains(m.dialog.title, "Launch") {
		t.Fatal(frame(t, m))
	}
	typeText(m, "remove")
	press(m, tea.KeyEnter)
	press(m, tea.KeyEnter)
	if len(out) != 0 {
		t.Fatal("default confirmation removed room")
	}
}
