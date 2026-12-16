package tui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
)

func nativeMember(a session.Member) bool {
	return a.ID != "" && adapters.For(a.AgentID).Protocol == adapters.Native
}

func (m *Model) openTerminal(name string) {
	if m.Terminal != nil {
		m.selectSession(m.RoomID)
		return
	}
	r := m.current()
	var opts []choice
	if r != nil && r.Shared {
		for _, a := range r.Members {
			if nativeMember(a) && (name == "" || strings.EqualFold(name, a.Name)) {
				opts = append(opts, choice{a.ID, a.Name + "   ·   " + a.State + "   ·   " + a.Agent})
			}
		}
	}
	switch len(opts) {
	case 0:
		m.notice = "No matching PTY member · /add"
	case 1:
		m.selectSession(opts[0].value)
	default:
		m.choose("Member terminals", opts, m.selectSession)
	}
}

// Bind both dialogs to the turn being reviewed, even across snapshot updates.
func (m *Model) terminalTurn(op, arg string) {
	if m.Terminal == nil || m.TurnToken == "" {
		m.notice = "Open an active PTY turn with F7"
		return
	}
	q := session.Request{ID: m.Active, Token: m.TurnToken}
	name := m.Terminal.Title
	confirm := func(title, text, hint string) {
		m.show("confirmTurn", title, nil)
		m.dialog.review = text
		m.dialog.hint = hint
		m.dialog.accept = func(value string) { q.Text = value; m.request(q) }
	}
	if m.PendingPrompt != "" {
		if op == "reply" {
			m.notice = "F8 to deliver the prompt first"
			return
		}
		if m.Offset > 0 {
			m.notice = "F4 to return to live output first"
			return
		}
		q.Op = "deliver"
		confirm("Send to "+name+" · verify the CLI is ready", m.PendingPrompt, "Enter send   ↑↓ inspect   Esc back")
		return
	}
	if op == "deliver" {
		m.notice = "Prompt already delivered"
		return
	}
	q.Op = "reply"
	edit := func(initial string) {
		m.inputValue("Edit "+name+"'s answer · exclude secrets, tools and approvals", initial, func(value string) {
			if strings.TrimSpace(value) != "" {
				confirm("Publish as "+name+" and advance the room?", value, "Enter share   ↑↓ inspect   Esc cancel")
			}
		})
		m.dialog.hint = "Enter preview   Esc cancel"
	}
	if arg != "" {
		edit(arg)
		return
	}
	opts := []choice{{"", "Write or paste an answer…"}}

	for _, line := range m.Lines {
		text := strings.TrimSpace(clean(ansi.Strip(line)))
		if text != "" {
			opts = append(opts, choice{text, text})
		}
	}
	// Freeze the visible rows so continuing output cannot change the selection.

	m.choose("Answer from "+name+" · choose a line to edit", opts, edit)
}

// Insert into the native editor only on request. Raw input may be a password,
// a permission decision or an application shortcut, so never buffer keystrokes.
func (m *Model) insertPrompt(body string) {
	s := m.current()
	if !m.native() || s.PID == 0 || s.Busy || m.Offset != 0 {
		m.notice = "Select a live, idle terminal · F4 to return to live output"
		return
	}
	prefix := strings.TrimSpace(m.cfg.Config().GlobalPrompt)
	if prefix == "" {
		m.notice = "Set a global prompt with /prompt first"
		return
	}
	if strings.HasPrefix(strings.TrimSpace(body), "/") {
		m.notice = "Type native slash commands directly"
		return
	}
	text := clean(strings.ReplaceAll(prefix, "\r\n", "\n")) + " " + clean(body)
	q := session.Request{ID: s.ID, Op: "insert", Target: strconv.Itoa(s.PID), Text: text}
	m.show("confirmTurn", "Insert into "+session.Short(s.Title)+" · verify an empty CLI prompt", nil)
	m.dialog.review = text
	m.dialog.hint = "Enter paste only   ↑↓ inspect   Esc cancel"
	m.dialog.accept = func(string) { m.request(q) }
}

// Native key events are opaque. Only text composed and reviewed here is
// eligible for automatic naming. A stale review cannot cross a relaunch.
func (m *Model) nativePrompt(text string) {
	s := m.current()
	if !m.native() || m.Terminal != nil || m.PromptTicket == "" || s.PID == 0 || m.Offset != 0 {
		m.notice = "Select a live standalone terminal · F4 for live output"
		return
	}
	q := session.Request{ID: s.ID, Op: "prompt", Token: m.PromptTicket}
	review := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		q.Text = value
		m.show("confirmTurn", "Verify an empty agent prompt · "+session.Short(s.Title), nil)
		m.dialog.review = value
		m.dialog.hint = "Enter send   Esc cancel"
		if s.Untitled && m.cfg.Config().Utility.Name {
			m.dialog.hint = "Enter send + name via utility model   Esc cancel"
		}
		m.dialog.accept = func(string) { m.request(q) }
	}
	if text != "" {
		review(text)
		return
	}
	m.inputValue("Terminal prompt   /   "+session.Short(s.Title), "", review)
	m.dialog.hint = "Enter review   Esc cancel"
}
