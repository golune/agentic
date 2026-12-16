package tui

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/golune/agentic/internal/session"
)

func workspace() session.Snapshot {
	return session.Snapshot{Active: "room", Rooms: []session.Session{{ID: "room", Title: "Launch", Shared: true, Status: "running", Policy: session.DefaultPolicy(), Members: []session.Member{
		{Name: "Nova", ID: "a", AgentID: "kilo-acp", State: "idle", PID: 1, Profile: session.Profile{Role: "Architect"}},
		{Name: "North", ID: "b", AgentID: "codex-rpc", State: "completed", PID: 2, Profile: session.Profile{Role: "Reviewer"}},
		{Name: "Shell", ID: "c", AgentID: "freebuff", State: "PTY", PID: 3, Profile: session.Profile{Role: "Tester"}},
	}}}}
}
func TestParticipantNavigation(t *testing.T) {
	m, out := model(t)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 25})
	v := workspace()
	m.Update(v)
	press(m, tea.KeyF9)
	if !m.inRail || !strings.Contains(frame(t, m), "Architect") {
		t.Fatal(frame(t, m))
	}
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	if m.dialog == nil || m.dialog.token != "North" {
		t.Fatal("structured target")
	}
	press(m, tea.KeyEsc)
	typeText(m, "/ask @No")
	press(m, tea.KeyEnter)
	if !strings.Contains(m.notice, "ambiguous") || len(out) != 0 {
		t.Fatal(m.notice)
	}
	typeText(m, "/ask @Nov")
	press(m, tea.KeyTab)
	if m.editor.Value() != "/ask @Nova " {
		t.Fatal(m.editor.Value())
	}
	typeText(m, "review")
	press(m, tea.KeyEnter)
	if len(out) != 1 {
		t.Fatal(len(out))
	}
	if q := <-out; q.Target != "Nova" || q.Text != "review" || q.Op != "send" {
		t.Fatal(q)
	}
	typeText(m, "/ask @Shell")
	press(m, tea.KeyEnter)
	if len(out) != 2 {
		t.Fatal(len(out))
	}
	<-out
	if q := <-out; q.Op != "select" || q.ID != "c" || q.Width != 93 {
		t.Fatal(q)
	}
	v.Active, v.RoomID = "c", "room"
	v.Terminal = &session.Session{Title: "Shell", ID: "c", AgentID: "freebuff", PID: 3}
	m.Update(v)
	if s := frame(t, m); !strings.Contains(s, "F7 detach") || !strings.Contains(s, "Shell / Launch") {
		t.Fatal(s)
	}
	press(m, tea.KeyF7)
	found := false
	for len(out) > 0 {
		q := <-out
		if q.Op == "select" && q.ID == "room" {
			found = true
		} else if q.Op != "resize" {
			t.Fatal(q)
		}
	}
	if !found {
		t.Fatal("no return")
	}
	m.Update(workspace())
	m.Update(tea.WindowSizeMsg{Width: 48, Height: 16})
	press(m, tea.KeyF9)
	if m.dialog == nil || m.dialog.name != "members" {
		t.Fatal("narrow roster")
	}
}
func TestFoldKeepsFailuresAndAttention(t *testing.T) {
	m, _ := model(t)
	v := workspace()
	v.Messages = []session.Message{{Role: "Assistant", Cycle: 2, Text: "hidden"}, {Role: "Error", Cycle: 2, Text: "failed command"}, {Role: "Attention", Cycle: 2, Text: "needs help"}}
	m.Update(v)
	m.folded = map[string]map[int]bool{m.Active: {2: true}}
	if got := frame(t, m); strings.Contains(got, "hidden") || !strings.Contains(got, "failed command") || !strings.Contains(got, "needs help") {
		t.Fatal(got)
	}
}
func TestWorkspaceFrames(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("AGENTIC_ASCII", "0")
	m, _ := model(t)
	m.motion.t = 10
	if m.animate() != nil {
		t.Fatal("idle dashboard clock")
	}
	m.cwd = "/work/agentic"
	v := workspace()
	stamp := time.Date(2026, 1, 1, 14, 7, 23, 0, time.Local).UnixMilli()
	v.Messages = []session.Message{{CreatedMs: stamp, Role: "You", Text: "@North Check the release build"}, {CreatedMs: stamp + 1000, Role: "Assistant", Speaker: "North", Text: "I’ll check the build and run the tests."}, {CreatedMs: stamp + 2000, Role: "Command", Text: "go test ./..."}, {CreatedMs: stamp + 4000, Role: "Result", Text: "ok   example.org/workspace"}, {CreatedMs: stamp + 5000, Role: "Tool", ToolName: "read_file", ToolTitle: "Read release notes", ToolStatus: "failed", ToolError: "CHANGELOG.md was not found"}}
	for _, dim := range []struct {
		name string
		w, h int
	}{{"dashboard", 92, 21}, {"room", 121, 30}, {"compact", 52, 19}, {"session", 110, 26}, {"usage", 110, 26}, {"context", 110, 26}, {"chat", 118, 31}, {"inbox", 100, 26}, {"library", 98, 27}, {"stats", 100, 28}, {"overview", 124, 32}} {
		m.Update(tea.WindowSizeMsg{Width: dim.w, Height: dim.h})
		switch dim.name {
		case "dashboard":
		case "session":
			single := active()
			single.Sessions = single.Sessions[:1]
			s := &single.Sessions[0]
			s.Title, s.Model, s.AgentName, s.CWD = "Build verification", "example/code-medium", "RPC agent", "/work/agentic"
			s.Tokens, s.Used, s.Window = 3240, 6400, 32000
			single.Messages = append([]session.Message(nil), v.Messages...)
			single.Messages[0].Text = "Check the release build"
			single.Messages[1].Speaker = ""
			m.Update(single)
		case "usage":
			m.command("status", "")
			m.resize()
		case "chat":
			m.dialog = nil
			m.Sessions[0].Desk = session.Workspace{Chat: true, Accent: "Teal", Completed: 4, Reported: 3240, Opened: stamp, Pinned: true}
			m.Sessions = append(m.Sessions, session.Session{ID: "second", Title: "Refine workspace search", AgentID: "codex-rpc", AgentName: "RPC agent", CWD: "/work/search", Desk: session.Workspace{Chat: true, Accent: "Orange", Completed: 2, Opened: stamp - 60000}}, session.Session{ID: "third", Title: "Document the release", AgentID: "kilo-acp", AgentName: "ACP agent", CWD: "/work/docs", Desk: session.Workspace{Accent: "Blue", Completed: 8}})
			m.summarize()
			m.resize()
		case "inbox":
			m.Inbox = []session.Attention{{ID: "request", SessionID: m.Active, Directory: "/work/agentic", Kind: "Command", Transport: "RPC", Member: "Builder", Description: "Run the release tests?\n\n  go test ./...", Created: stamp * 1e6}}
			m.openRequest(m.Inbox[0])
			m.resize()
		case "library":
			m.library("recent")
			m.resize()
		case "stats":
			m.statistics()
			m.resize()
		case "overview":
			m.dialog = nil
			m.Active = ""
			m.summarize()
			m.resize()
		case "context":
			m.dialog = nil
			m.actions(m.Sessions[0])
			m.resize()
		default:
			m.Update(v)
		}
		m.motion.t += 1 // Export the settled frame after navigation.
		s := frame(t, m)
		if dim.name == "usage" && !strings.Contains(s, "Thread tokens") {
			t.Fatal(s)
		}
		if dim.name == "context" && !strings.Contains(s, "Remove session") {
			t.Fatal(s)
		}
		if dim.name == "room" && (!strings.Contains(s, "14:07:23") || !strings.Contains(s, "CHANGELOG.md")) {
			t.Fatal(s)
		}
		lines := strings.Split(s, "\n")
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], " ")
		}
		s = strings.TrimRight(strings.Join(lines, "\n"), "\n")
		if os.Getenv("AGENTIC_CAPTURE") == "1" {
			captureSVG(t, m, dim.name)
			if err := os.WriteFile("../../docs/frames/"+dim.name+".txt", []byte(s+"\n"), 0644); err != nil {
				t.Fatal(err)
			}
		} else {
			data, err := os.ReadFile("../../docs/frames/" + dim.name + ".txt")
			if err != nil || string(data) != s+"\n" {
				t.Fatalf("frame %s changed: %v\n%s", dim.name, err, s)
			}
		}
	}
}

func TestActivityLabelMotion(t *testing.T) {
	m, _ := model(t)
	before := m.activityLabel("working")
	m.motion.t = .14
	if after := m.activityLabel("working"); after == before || !strings.Contains(after, "working") {
		t.Fatalf("unexpected activity transition %q to %q", before, after)
	}
	m.cfg.Config().ReducedMotion = true
	if got := m.activityLabel("working"); got != "working" {
		t.Fatalf("reduced motion label %q", got)
	}
}
