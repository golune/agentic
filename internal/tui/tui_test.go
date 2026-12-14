package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kilocode/agentic/internal/config"
	"github.com/kilocode/agentic/internal/discovery"
	"github.com/kilocode/agentic/internal/session"
)

func model(t *testing.T) (*Model, chan session.Request) {
	t.Helper()
	cfg, err := config.NewService(filepath.Join(t.TempDir(), "test.json"))
	if err != nil {
		t.Fatal(err)
	}
	out := make(chan session.Request, 256)
	m := NewModel(cfg, []discovery.Agent{discovery.KnownAgents["codex"]}, "/work/猫", nil, out)
	m.Update(tea.WindowSizeMsg{Width: 90, Height: 24})
	<-out
	return m, out
}
func typeText(m *Model, text string) {
	for _, r := range text {
		m.Update(tea.KeyPressMsg{Text: string(r), Code: r})
	}
}
func press(m *Model, key rune) { m.Update(tea.KeyPressMsg{Code: key}) }
func frame(t *testing.T, m *Model) string {
	t.Helper()
	v := m.View()
	s := ansi.Strip(v.Content)
	lines := strings.Split(s, "\n")
	if !v.AltScreen || !utf8.ValidString(v.Content) || len(lines) != m.height {
		t.Fatalf("bad frame %dx%d %q", m.width, m.height, s)
	}
	for i, l := range lines {
		if w := ansi.StringWidth(l); w != m.width {
			t.Fatalf("%dx%d row %d width %d: %q", m.width, m.height, i, w, l)
		}
	}
	if next := m.View(); next.Content != v.Content {
		t.Fatal("unstable frame")
	}
	return s
}
func active() session.Snapshot {
	return session.Snapshot{Active: "1", Sessions: []session.Session{{ID: "1", AgentID: "codex-rpc", Title: strings.Repeat("猫🦊", 20), CWD: "/tmp/项目", Status: "running", PID: 1}, {ID: "2", Title: "B"}}, Messages: []session.Message{{Role: "You", Text: "hello 界"}}, Lines: []string{"\x1b[32mhello 界\x1b[0m", strings.Repeat("猫", 120)}}
}
func TestLayout(t *testing.T) {
	m, _ := model(t)
	if !strings.Contains(frame(t, m), "Start a session") {
		t.Fatal("landing")
	}
	for _, dim := range [][2]int{{120, 36}, {80, 24}, {55, 15}, {39, 9}, {16, 6}, {9, 3}, {1, 1}, {91, 20}} {
		t.Run(fmt.Sprint(dim), func(t *testing.T) {
			m.Update(tea.WindowSizeMsg{Width: dim[0], Height: dim[1]})
			m.Update(session.Snapshot{})
			frame(t, m)
			m.Update(active())
			before := frame(t, m)
			if dim[0] > 20 && !strings.Contains(before, "hello 界") {
				t.Fatal(before)
			}
			typeText(m, "/")
			frame(t, m)
			for range 12 {
				press(m, tea.KeyDown)
			}
			frame(t, m)
			press(m, tea.KeyEscape)
			typeText(m, "/theme")
			press(m, tea.KeyEnter)
			frame(t, m)
			press(m, tea.KeyEscape)
			if got := frame(t, m); got != before {
				t.Fatalf("overlay leaked\n%s\n%s", before, got)
			}
		})
	}
}
func TestComposer(t *testing.T) {
	m, out := model(t)
	m.Update(active())
	<-out
	for _, text := range []string{"query q/猫", "//help", "/rename my project"} {
		typeText(m, text)
		press(m, tea.KeyEnter)
		select {
		case r := <-out:
			if r.ID != "1" || r.Text != strings.TrimPrefix(strings.TrimPrefix(text, "/rename "), "/") {
				t.Fatal(r)
			}
		default:
			t.Fatal("no input", text)
		}
	}
	typeText(m, "/re")
	if !strings.Contains(frame(t, m), "/rename") {
		t.Fatal("no autocomplete")
	}
	press(m, tea.KeyTab)
	typeText(m, "猫")
	press(m, tea.KeyEnter)
	if r := <-out; r.Op != "rename" || r.Text != "猫" {
		t.Fatal(r)
	}
	typeText(m, "draft")
	press(m, tea.KeyTab)
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if a, b := <-out, <-out; a.Op != "draft" || a.Text != "draft" || b.Op != "select" || b.ID != "2" {
		t.Fatal(a, b)
	}
}
func TestStructuredChat(t *testing.T) {
	m, _ := model(t)
	s := active()
	s.Sessions[0].AgentID = "codex-rpc"
	s.Messages = []session.Message{{Role: "Assistant", Text: "**strong**\n\n```go\nvar answer = 42\n```"}}
	m.Update(s)
	got := frame(t, m)
	if !strings.Contains(got, "answer") || strings.Contains(got, "**strong**") || strings.Contains(got, "```") {
		t.Fatal(got)
	}
}
