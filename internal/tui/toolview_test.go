package tui

import (
	"image"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kilocode/agentic/internal/session"
)

func toolSnapshot(msgs ...session.Message) session.Snapshot {
	return session.Snapshot{
		Active: "1",
		Sessions: []session.Session{{
			ID: "1", AgentID: "kilo-acp", Title: "Kilo", CWD: "/work", Status: "running", PID: 1,
		}},
		Messages: msgs,
	}
}

func toolMessage(id uint64, callID, status, output string) session.Message {
	return session.Message{
		ID:            id,
		Role:          "Tool",
		ToolCallID:    callID,
		ToolOwner:     "kilo",
		ToolSession:   "acp-session",
		ToolTitle:     "Locate stub lines",
		ToolName:      "grep",
		ToolKind:      "search",
		ToolStatus:    status,
		ToolInput:     `{"command":"grep -rn stub internal/ui/model.go","cwd":"/work"}`,
		ToolOutput:    output,
		ToolError:     "",
		ToolContent:   `[{"type":"content","content":{"type":"text","text":` + `"stub"` + `}}]`,
		ToolLocations: `[{"path":"internal/ui/model.go","line":360}]`,
		ToolRawOutput: `{"exitCode":0}`,
		ToolCWD:       "/work",
		ToolStartedMs: 1000,
		ToolEndedMs:   1250,
		ToolExitCode:  0,
		ToolHasExit:   true,
	}
}

func TestToolCallCompactAndExpandable(t *testing.T) {
	m, _ := model(t)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m.expanded["1"] = false
	m.Update(toolSnapshot(toolMessage(1, "call-1", "completed", "internal/ui/model.go:360: stub")))

	collapsed := frame(t, m)
	if !strings.Contains(collapsed, "✓ Locate stub lines") {
		t.Fatalf("missing compact title:\n%s", collapsed)
	}
	if !strings.Contains(collapsed, "grep · internal/ui/model.go:360 · completed") {
		t.Fatalf("missing compact summary:\n%s", collapsed)
	}
	if strings.Contains(collapsed, "grep -rn stub internal/ui/model.go") {
		t.Fatalf("collapsed entry leaked details:\n%s", collapsed)
	}

	// Clicking the header toggles only this entry. Updates preserve the state.
	pt := m.chatArea().Min
	m.beginSelection(pt)
	m.endSelection(pt)
	m.Update(tea.WindowSizeMsg{Width: 110, Height: 64})
	expanded := frame(t, m)
	for _, want := range []string{
		"grep -rn stub internal/ui/model.go",
		"Working directory:",
		"Output:",
		"internal/ui/model.go:360: stub",
		"Duration:",
		"250ms",
		"Exit code:",
		"Structured results:",
	} {
		if !strings.Contains(expanded, want) {
			t.Fatalf("expanded view missing %q:\n%s", want, expanded)
		}
	}
	m.Update(toolSnapshot(toolMessage(1, "call-1", "completed", "internal/ui/model.go:360: stub\nmore output")))
	after := frame(t, m)
	if !strings.Contains(after, "Working directory:") || !strings.Contains(after, "more output") {
		t.Fatalf("update collapsed entry:\n%s", after)
	}
	if !m.toolOpen(m.Active + "\x00" + messageToolKey(toolMessage(1, "call-1", "completed", ""))) {
		t.Fatal("expansion state lost")
	}
}

func TestToolCallExpansionIndependentAndSelection(t *testing.T) {
	m, _ := model(t)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	m.expanded["1"] = false
	second := toolMessage(2, "call-2", "in_progress", "line a\nline b")
	second.ToolTitle = "Inspect rendering implementation"
	second.ToolName = "sed"
	second.ToolKind = "execute"
	second.ToolLocations = ""
	second.ToolInput = `{"command":"sed -n '1,20p' internal/ui/model.go"}`
	m.Update(toolSnapshot(toolMessage(1, "call-1", "completed", "first output"), second))
	before := frame(t, m)
	if !strings.Contains(before, "✓ Locate stub lines") || !strings.Contains(before, "◌ Inspect rendering implementation") {
		t.Fatalf("missing entries:\n%s", before)
	}
	// Open the second entry only.
	key2 := m.Active + "\x00" + messageToolKey(second)
	m.toolExpanded[key2] = true
	m.chat = chatCache{}
	frame(t, m)
	if m.toolOpen(m.Active + "\x00" + messageToolKey(toolMessage(1, "call-1", "completed", ""))) {
		t.Fatal("first entry unexpectedly expanded")
	}
	lines := ansi.Strip(strings.Join(m.chat.lines, "\n"))
	if !strings.Contains(lines, "sed -n") || !strings.Contains(lines, "line a") {
		t.Fatalf("second entry details missing: %v", m.chat.lines)
	}
	// Copying expanded details remains supported.
	r := m.chatArea()
	top := m.topRow()
	firstBody, lastBody := -1, -1
	for i, row := range m.chat.rows[top:] {
		if !row.header {
			if firstBody < 0 {
				firstBody = i
			}
			lastBody = i
		}
	}
	if firstBody < 0 {
		t.Fatal("no selectable tool detail rows")
	}
	a := image.Pt(r.Min.X, r.Min.Y+firstBody)
	b := image.Pt(r.Max.X-1, r.Min.Y+lastBody)
	m.beginSelection(a)
	m.dragTo(b)
	m.endSelection(b)
	if got := m.selectedText(); !strings.Contains(got, "line a") || !strings.Contains(got, "line b") {
		t.Fatalf("expanded tool detail not selectable: %q", got)
	}
}

func TestToolCallCollaborativeProjectionSingleEntry(t *testing.T) {
	m, _ := model(t)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	msg := toolMessage(77, "call-1", "completed", "all checks passed")
	msg.ToolTitle = "Retest with longer deadline"
	msg.Speaker = "agent1 · Kilo Code · kilo · org/model"
	msg.Turn, msg.Cycle = 2, 1
	room := session.Session{ID: "room", Title: "lab", Shared: true, Status: "running", Members: []session.Member{{ID: "agent1", Name: "agent1", Agent: "Kilo Code", State: "idle"}}}
	m.Update(session.Snapshot{
		Active:   room.ID,
		Rooms:    []session.Session{room},
		Messages: []session.Message{msg},
	})
	frame(t, m)
	if len(m.chat.blocks) != 1 {
		t.Fatalf("collaborative transcript projected %d blocks", len(m.chat.blocks))
	}
	collapsed := frame(t, m)
	if !strings.Contains(collapsed, "✓ Retest with longer deadline · agent1") {
		t.Fatalf("missing agent attribution:\n%s", collapsed)
	}
}

func TestToolCallUpdateKeepsOrderAndScroll(t *testing.T) {
	m, _ := model(t)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 16})
	m.expanded["1"] = false
	var msgs []session.Message
	msgs = append(msgs, session.Message{ID: 100, Role: "You", Text: "question"})
	for i := range 6 {
		msgs = append(msgs, toolMessage(uint64(101+i), "call-"+string(rune('a'+i)), "completed", "out"))
	}
	m.Update(toolSnapshot(msgs...))
	frame(t, m)
	m.scrollBy(5)
	scrolled := m.scroll
	if scrolled == 0 {
		t.Skip("transcript shorter than viewport in this layout")
	}
	// Update the last entry; its position must stay the same.
	updated := msgs[len(msgs)-1]
	updated.ToolOutput = "out\nmore"
	msgs[len(msgs)-1] = updated
	m.Update(toolSnapshot(msgs...))
	frame(t, m)
	if m.scroll < scrolled {
		t.Fatalf("scroll jumped back: %d -> %d", scrolled, m.scroll)
	}
	if len(m.chat.blocks) != len(msgs) || m.chat.blocks[len(m.chat.blocks)-1].id != updated.ID {
		t.Fatalf("entry identity or order changed: %+v", m.chat.blocks)
	}
}
