package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/session"
	"strings"
	"testing"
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
