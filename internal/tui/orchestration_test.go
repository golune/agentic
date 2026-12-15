package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/kilocode/agentic/internal/session"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func roomModel(t *testing.T) (*Model, chan session.Request) {
	m, out := model(t)
	m.Update(session.Snapshot{Active: "room", Rooms: []session.Session{{ID: "room", Title: "Lab", Shared: true, Policy: session.DefaultPolicy(), Status: "running", Members: []session.Member{{Name: "Nova", PID: 1, State: "idle"}, {Name: "Echo", PID: 2, State: "idle"}}}}})
	return m, out
}
func TestRoomCommands(t *testing.T) {
	m, out := roomModel(t)
	for _, q := range []struct{ line, op, target, text string }{
		{"/mode parallel", "policy", "mode", "parallel"},
		{"/budget timeout 20", "policy", "timeout", "20"},
		{"/supervisor Nova", "policy", "supervisor", "Nova"},
		{"/role Echo reviewer", "profile", "Echo", "reviewer"},
		{"/permissions Echo deny", "profile", "Echo", "deny"},
		{"/agentprompt Echo check tests", "profile", "Echo", "check tests"},
		{"/roomprompt prefix", "policy", "roomprompt", "prefix"},
		{"/mention Echo analyze", "send", "Echo", "analyze"},
		{"@Nova hi", "send", "Nova", "hi"},
		{"role test", "send", "", "role test"},
		{"/pause", "pause", "", ""},
		{"/resume", "resume", "", ""},
		{"/stop", "interrupt", "", ""},
		{"/context Echo", "inspect", "Echo", "context"},
	} {
		typeText(m, q.line)
		press(m, tea.KeyEnter)
		if len(out) != 1 {
			t.Fatalf("no request for %s: %s", q.line, frame(t, m))
		}
		req := <-out
		if req.ID != "room" || req.Op != q.op || req.Target != q.target || req.Text != q.text {
			t.Fatalf("%s: %+v", q.line, req)
		}
	}
	typeText(m, "@N")
	press(m, tea.KeyTab)
	if m.editor.Value() != "@Nova " {
		t.Fatal(m.editor.Value())
	}
}
func TestRoomPanels(t *testing.T) {
	m, _ := roomModel(t)
	for _, d := range [][2]int{{128, 34}, {96, 24}, {46, 12}, {19, 8}} {
		m.Update(tea.WindowSizeMsg{Width: d[0], Height: d[1]})
		for _, name := range []string{"manage", "budget", "defaults", "queue", "profile", "permissions", "mode", "settings", "groups"} {
			m.command(name, "")
			m.resize()
			frame(t, m)
			press(m, tea.KeyEsc)
		}
	}
	m.motion.running = false
	m.motion.t = m.motion.awake + 5
	if m.animate() != nil {
		t.Fatal("idle room scheduled a tick")
	}
}
func TestDetachedWorktree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip(err)
	}
	m, _ := roomModel(t)
	root := t.TempDir()
	t.Setenv("HOME", root)
	m.cwd = filepath.Join(root, "repo")
	git := func(args ...string) string {
		data, err := exec.Command("git", args...).CombinedOutput()
		if err != nil {
			t.Fatal(string(data), err)
		}
		return strings.TrimSpace(string(data))
	}
	git("init", "-q", m.cwd)
	git("-C", m.cwd, "-c", "user.name=local", "-c", "user.email=test@example.invalid", "commit", "-q", "--allow-empty", "-m", "initial")
	path := filepath.Join(root, "isolated branch")
	result := m.worktree(path)().(worktreeResult)
	if result.err != nil {
		t.Fatal(result.err)
	}
	if git("-C", path, "rev-parse", "--abbrev-ref", "HEAD") != "HEAD" {
		t.Fatal("expected detached checkout")
	}
	if m.worktree(path) != nil {
		t.Fatal("overwrote existing workspace")
	}
}
