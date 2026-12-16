package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/golune/agentic/internal/session"
)

type summary struct {
	busy int
	done int64
}

func newer(a, b session.Session) int {
	if a.Desk.Pinned != b.Desk.Pinned {
		if a.Desk.Pinned {
			return -1
		}
		return 1
	}
	return cmp.Compare(b.Desk.Opened, a.Desk.Opened)
}
func (m *Model) summarize() {
	m.totals = summary{}
	m.recent = m.recent[:0]
	clear(m.chatRows)
	m.chatRows = m.chatRows[:0]
	if s := m.current(); s != nil && s.Desk.Chat {
		for _, v := range m.Sessions {
			if v.Desk.Chat && (!v.Desk.Archived || s.ID == v.ID) {
				m.chatRows = append(m.chatRows, v)
			}
		}
	}
	visit := func(s session.Session) {
		if s.Busy {
			m.totals.busy++
		}
		m.totals.done += s.Desk.Completed
		if s.Archived || s.Desk.Archived || m.Active != "" {
			return
		}
		i := len(m.recent)
		for i > 0 && newer(s, m.recent[i-1]) < 0 {
			i--
		}
		if i >= 8 {
			return
		}
		if len(m.recent) < 8 {
			m.recent = append(m.recent, session.Session{})
		}
		copy(m.recent[i+1:], m.recent[i:])
		m.recent[i] = s
	}
	for _, s := range m.Sessions {
		visit(s)
	}
	for _, s := range m.Rooms {
		visit(s)
	}
}
func (m *Model) library(filter string) {
	if filter == "" {
		m.choose("Library   /   Browse by", []choice{{"recent", "Recently opened"}, {"pinned", "Pinned"}, {"active", "Live processes"}, {"busy", "Background work"}, {"attention", "Questions and approvals"}, {"chat", "AgenticChat"}, {"project", "Group by directory"}, {"name", "Sort by name"}, {"archived", "Archived"}}, m.library)
		return
	}
	rows := slices.Clone(m.sideRows())
	slices.SortStableFunc(rows, func(a, b session.Session) int {
		switch filter {
		case "name":
			return strings.Compare(session.Short(a.Title), session.Short(b.Title))
		case "project":
			if a.CWD != b.CWD {
				return strings.Compare(a.CWD, b.CWD)
			}
		}
		return newer(a, b)
	})
	var opts []choice
	if filter == "chat" {
		opts = append(opts, choice{"+", "＋  New conversation"})
	}
	for _, s := range rows {
		archived := s.Archived || s.Desk.Archived
		live := s.PID > 0 || slices.ContainsFunc(s.Members, func(a session.Member) bool { return a.PID > 0 })
		if archived != (filter == "archived") || filter == "active" && !live || filter == "chat" && !s.Desk.Chat || filter == "busy" && !s.Busy || filter == "attention" && !slices.ContainsFunc(m.Inbox, func(q session.Attention) bool { return q.SessionID == s.ID }) || filter == "pinned" && !s.Desk.Pinned {
			continue
		}
		label := session.Short(s.Title)
		if s.Desk.Chat {
			label = "Chat · " + label
		}
		if s.Shared {
			label = "Room · " + label
		}
		if s.Desk.Pinned {
			label = m.icon("pin") + " " + label
		}
		if filter == "project" {
			label = shortPath(s.CWD) + "  /  " + label
		}
		label += "   " + s.State() + "   " + s.AgentName + "   " + s.Model
		if filter != "project" {
			label += "   " + shortPath(s.CWD)
		}
		opts = append(opts, choice{s.ID, label})
	}
	if len(opts) == 0 {
		m.notice = "No matches · " + filter
		return
	}
	m.choose("Library   /   "+filter, opts, func(id string) {
		if id == "+" {
			m.newChat(nil)
			return
		}
		for _, s := range m.sideRows() {
			if id == s.ID {
				if filter == "chat" {
					m.selectSession(id)
				} else {
					m.actions(s)
				}
				return
			}
		}
	})
	m.dialog.sessionList = true
}
func dateOf(ms int64) string {
	if ms <= 0 {
		return "—"
	}
	return time.UnixMilli(ms).Local().Format("02 Jan 2006 15:04")
}
func measured(n int64) string {
	if n <= 0 {
		return "—"
	}
	return fmt.Sprint(n)
}
func (m *Model) statistics() {
	var b strings.Builder
	var approves, denies, duration int64
	fmt.Fprintf(&b, "Workspace   /   %d sessions    %d rooms\n%d working    %d pending    %d completed turns\n", len(m.Sessions), len(m.Rooms), m.totals.busy, len(m.Inbox), m.totals.done)
	rows := slices.Clone(m.sideRows())
	slices.SortStableFunc(rows, func(a, b session.Session) int { return cmp.Compare(b.Desk.Last, a.Desk.Last) })
	peak := int64(1)
	for _, s := range rows {
		v := s.Desk
		peak = max(peak, v.Completed)
		approves += v.Approved
		denies += v.Denied
		duration += v.DurationMS
	}
	fmt.Fprintf(&b, "Decisions   %d approved    %d denied\nMeasured agent time   %s\n\nCompleted agent turns    ·    latest first\n", approves, denies, time.Duration(duration)*time.Millisecond)
	for _, s := range rows {
		v := s.Desk
		fmt.Fprintf(&b, "%s  %d   %s   %s\n", progress(v.Completed, peak, 12), v.Completed, session.Short(s.Title), dateOf(v.Last))
	}
	b.WriteString("\nReported tokens   /   input · output · total\n")
	for _, s := range rows {
		if s.Shared {
			continue
		}
		v := s.Desk
		fmt.Fprintf(&b, "%s   %s   %s\n  %s  ·  %s  ·  %s\n", session.Short(s.Title), s.AgentName, s.Model, measured(v.Input), measured(v.Output), measured(v.Reported))
	}
	b.WriteString("\n— unavailable. ACP reports accumulate. RPC shows thread totals.\nProvider billing unavailable. See /status for room estimates.")
	m.inspect(cleanLines(b.String()))
	m.dialog.title = "Activity   /   Saved workspace"
}
func cleanLines(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = clean(l)
	}
	return strings.Join(lines, "\n")
}
