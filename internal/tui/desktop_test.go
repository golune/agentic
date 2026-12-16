package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInboxFocusAndChat(t *testing.T) {
	m, out := model(t)
	a := active()
	a.Sessions[0].Desk.Chat = true
	a.Inbox = []session.Attention{{ID: "ticket", SessionID: "2", Description: "review command", Member: "Other"}}
	m.Update(a)
	typeText(m, "draft")
	shortcut := tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift}
	m.Update(shortcut)
	if m.dialog == nil || !strings.Contains(m.dialog.review, "review command") {
		t.Fatal(frame(t, m))
	}
	press(m, tea.KeyEsc)
	if m.editor.Value() != "draft" || len(out) != 0 || len(m.navigation()) != 1 {
		t.Fatal("lost draft or scope")
	}
	m.Update(shortcut)
	press(m, tea.KeyEnter)
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if len(out) != 1 {
		t.Fatal("missing response")
	}
	if r := <-out; r.ID != "2" || r.Op != "approve" || r.Token != "ticket" {
		t.Fatal(r)
	}
	m.Update(tea.KeyPressMsg{Code: 'j', Mod: tea.ModAlt})
	if m.dialog == nil || !strings.Contains(m.dialog.title, "chat") {
		t.Fatal("chat key")
	}
	press(m, tea.KeyEsc)
	a.Sessions[0].AgentID = "freebuff"
	a.Sessions[0].Desk.Chat = false
	m.Update(a)
	m.Update(shortcut)
	if m.dialog != nil || len(out) == 0 {
		t.Fatal("PTY shortcut intercepted")
	}
}
func TestChatFileScope(t *testing.T) {
	dir := t.TempDir()
	for _, v := range []struct{ name, text string }{{"readme", "hello 猫"}, {"secret", "password=secret"}} {
		if err := os.WriteFile(filepath.Join(dir, v.name), []byte(v.text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("../", filepath.Join(dir, "escape")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../readme", "secret", "escape/" + filepath.Base(dir) + "/readme", "/etc/hosts"} {
		if _, err := attachment(dir, path); err == nil {
			t.Fatal(path)
		}
	}
	if s, err := attachment(dir, "readme"); err != nil || s != "hello 猫" {
		t.Fatal(err)
	}
}

func TestWorkspaceThemesAndDraft(t *testing.T) {
	m, out := model(t)
	v := active()
	v.Sessions[0].Desk.Chat = true
	v.Sessions[0].Draft = literalDraft("/stop")
	m.Update(v)
	press(m, tea.KeyEnter)
	if len(out) != 1 {
		t.Fatal("missing text")
	}
	if r := <-out; r.Op != "send" || r.Text != "/stop" {
		t.Fatal(r)
	}
	for _, d := range theme.Builtins() {
		m.cfg.Config().Theme = d.ID
		m.theme()
		for _, w := range []int{42, 76, 118} {
			m.Update(tea.WindowSizeMsg{Width: w, Height: 23})
			for _, op := range []string{"chat", "stats", "inbox", "access", "library", "coordinate"} {
				m.command(op, "")
				m.resize()
				frame(t, m)
				m.dialog = nil
			}
		}
	}
}
