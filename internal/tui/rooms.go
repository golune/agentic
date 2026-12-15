package tui

import (
	"fmt"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"

	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/session"
)

func (m *Model) sideRows() []session.Session {
	if len(m.Rooms) == 0 {
		return m.Sessions
	}
	return append(m.Sessions[:len(m.Sessions):len(m.Sessions)], m.Rooms...)
}
func roomLabel(r session.Session) string {
	names := []string{}
	for _, member := range r.Members {
		names = append(names, member.Name)
	}
	if len(names) == 0 {
		return "/add agents"
	}
	return strings.Join(names, ", ")
}
func (m *Model) roomCommand(name, arg string) {
	switch name {
	case "room":
		if arg == "" {
			m.show("room", "New shared session · name", nil)
			return
		}
		m.SaveDraft()
		m.request(session.Request{Op: "room", Text: arg})
		return
	case "rooms":
		if arg == "" {
			m.switchTab(sharedTab)
			if m.Active != "" {
				m.selectSession("")
			}
			return
		}
		for _, r := range m.Rooms {
			if r.ID == arg || r.Title == arg {
				m.selectSession(r.ID)
				return
			}
		}
		m.notice = "Unknown room · /rooms"
		return
	}
	r := m.current()
	if r == nil || !r.Shared {
		m.notice = "Open a shared session with /rooms or create one with /room"
		return
	}
	switch name {
	case "add":
		opts := []choice{}
		for _, a := range m.agents {
			if adapters.For(a.ID).Protocol != adapters.ACP {
				continue
			}
			if a.ID == arg || adapters.For(a.ID).Base == arg {
				m.createStep(&creation{agent: a, room: r.ID}, "directory")
				return
			}
			opts = append(opts, choice{a.ID, a.Name + "   ·   " + a.ID})
		}
		if len(opts) == 0 || arg != "" {
			m.notice = "ACP agent unavailable · install Kilo or OpenCode and /refresh"
			return
		}
		m.show("add", "Add a fresh ACP agent · "+r.Title, opts)
		m.dialog.hint = "Room answers are shared with peers. Agents can use tools."
	case "remove", "lead", "relay", "ask", "members":
		if len(r.Members) == 0 {
			m.notice = "No members · /add to start"
			return
		}
		if arg == "" {
			var opts []choice
			for _, a := range r.Members {
				opts = append(opts, choice{a.Name, fmt.Sprintf("%s  ·  %s  ·  %s  ·  %s  ·  %s", a.Name, a.State, a.Agent, a.Model, shortPath(a.CWD))})
			}
			m.show(name, "Room / "+name, opts)
			m.dialog.hint = "Enter address member   Esc back"
			if name == "lead" {
				m.dialog.hint = "Enter move first   Esc cancel"
			}
			if name == "remove" {
				m.dialog.hint = "Enter stop and remove   Esc cancel"
			}
			return
		}
		if name == "remove" || name == "lead" {
			m.op(name, arg)
			return
		}
		who, body, _ := strings.Cut(arg, " ")
		if strings.TrimSpace(body) == "" {
			if name == "relay" {
				m.show("relaytext", "Relay last answer to "+who+" · add instructions", nil)
			} else {
				m.show("asktext", "Ask "+who+" · visible in room", nil)
			}
			m.dialog.token = who
			return
		}
		if r.Busy {
			m.notice = "Discussion already running"
			return
		}
		m.request(session.Request{Op: "send", ID: r.ID, Target: who, Text: body, Relay: name == "relay"})
	case "cancel":
		m.op("interrupt", "")
	case "disband":
		if arg != "confirm" {
			m.show("disband", "Stop all members and delete room history?", []choice{{"back", "Keep room"}, {"confirm", "Stop and delete " + r.Title}})
			return
		}
		m.op("disband", "")
	}
}

func (m *Model) rosterTop() int {
	return 6 + 2*(len(m.Sessions)+len(m.Rooms)-m.layout.sideFirst)
}

// Keep the speaking order visible without reserving transcript space.
func (m *Model) drawMembers(scr uv.Screen, s *session.Session) {
	y := m.rosterTop()
	side, c := m.layout.side, m.colors
	if len(s.Members) == 0 || y+1 >= side.Max.Y {
		return
	}
	row(scr, 2, y, side.Dx()-3, bold(c.Muted, "MEMBERS  ·  /ask"))
	for i, a := range s.Members {
		y = m.rosterTop() + 1 + 2*i
		if y >= side.Max.Y {
			break
		}
		mark, fg := "○", c.FG
		if a.Name == s.Speaker {
			mark, fg = "◉", m.glow(float64(i))
		}
		if a.State == "failed" || a.State == "offline" || a.State == "approval" {
			mark, fg = "!", c.Warning
		}
		row(scr, 1, y, side.Dx()-2, bold(fg, mark+" "+clean(a.Name))+paint(c.Muted, "  "+a.State))
		if y+1 < side.Max.Y {
			row(scr, 3, y+1, side.Dx()-4, paint(c.Muted, clean(a.Model)))
		}
	}
}
