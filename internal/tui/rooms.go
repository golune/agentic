package tui

import (
	"fmt"
	"image"
	"slices"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/theme"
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
			m.createRoom()
			return
		}
		m.SaveDraft()
		defaults := m.cfg.Config().Defaults
		m.request(session.Request{Op: "room", Text: arg, Defaults: &defaults})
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
			if r.ID == arg || r.Title == arg || strings.EqualFold(session.Short(r.Title), arg) {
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
		for _, native := range []bool{false, true} {
			for _, a := range m.agents {
				mode := adapters.For(a.ID)
				if (mode.Protocol == adapters.Native) != native || !adapters.RoomCapable(a.ID) {
					continue
				}
				id := a.ID
				if native {
					id += "-pty"
				}
				if id == arg || mode.Base == arg {
					path := m.workdir
					if path == "" {
						path = r.CWD
					}
					m.createStep(&creation{agent: a, room: r.ID, path: path}, "directory")
					m.workdir = ""
					return
				}
				opts = append(opts, choice{id, a.Name + "   ·   " + string(mode.Protocol) + "   ·   " + adapters.KindLabel(a.ID) + "   ·   " + id})
			}
		}
		if len(opts) == 0 || arg != "" {
			m.notice = "Agent unavailable · /refresh then /add"
			return
		}
		m.show("add", "Add a member · "+session.Short(r.Title), opts)
		m.dialog.hint = "Room answers are shared with peers. Agents can use tools."
	case "remove", "lead", "relay", "ask", "members":
		if len(r.Members) == 0 {
			m.notice = "No members · /add to start"
			return
		}
		if arg == "" {
			var opts []choice
			for _, a := range r.Members {
				kind := ""
				if adapters.IsCustom(a.AgentID) {
					kind = "  ·  Custom"
				}
				opts = append(opts, choice{a.Name, fmt.Sprintf("%s  ·  %s  ·  %s%s  ·  %s  ·  %s", a.Name, a.State, a.Agent+" "+string(adapters.For(a.AgentID).Protocol), kind, a.Model, shortPath(a.CWD))})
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
			m.show("disband", "Stop all members and delete room history?", []choice{{"back", "Keep room"}, {"confirm", "Stop and delete " + session.Short(r.Title)}})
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
	row(scr, 2, y, side.Dx()-3, m.styled(theme.ComponentSidebar, c.Muted, true, "MEMBERS  ·  /ask"))
	for i, a := range s.Members {
		y = m.rosterTop() + 1 + 2*i
		if y >= side.Max.Y {
			break
		}
		mark, fg := "○", c.FG
		if a.Profile.Avatar != "" {
			mark = a.Profile.Avatar
		}
		if a.Profile.Color != "" {
			fg = accent(a.Profile.Color, fg)
		}
		if a.Profile.Muted {
			mark, fg = "×", c.Muted
		}
		if slices.Contains(s.Pending, a.Name) && !a.Profile.Muted {
			mark, fg = "◌", c.Muted
		}
		if slices.Contains(s.Running, a.Name) {
			mark, fg = "◉", m.glow(float64(i))
			if m.level() > 0 && !m.cfg.Config().QuietEffects {
				seq, tone := m.signalStyle(a.State)
				frames := []rune(seq)
				mark, fg = string(frames[int(m.motion.t*9)%len(frames)]), tone
			}
		}
		if a.State == "failed" || a.State == "offline" || a.State == "approval" {
			mark, fg = "!", c.Warning
		}
		row(scr, 1, y, side.Dx()-2, m.styled(theme.ComponentSidebar, fg, true, mark+" "+clean(a.Name))+m.styled(theme.ComponentMuted, c.Muted, false, "  "+a.State))
		if y+1 < side.Max.Y {
			row(scr, 3, y+1, side.Dx()-4, m.styled(theme.ComponentMuted, c.Muted, false, clean(memberStats(a, m.cfg.Config().HideUsage))))
		}
	}
}

func memberStats(a session.Member, hidden bool) string {
	label := string(adapters.For(a.AgentID).Protocol) + " · " + a.Model
	if !hidden && a.Used > 0 {
		label = fmt.Sprintf("%d ctx · %s", a.Used, label)
	} else if !hidden && a.Tokens > 0 {
		label = fmt.Sprintf("%dt · %s", a.Tokens, label)
	}
	return label
}

// A narrow lane for active workers and upcoming turns. Animation stays
// outside the transcript, so text selection and scroll positions are stable.
func (m *Model) activityBar(scr uv.Screen, r image.Rectangle, s session.Session) {
	c := m.colors
	status := fmt.Sprintf("%s   %d active   %d waiting", s.Policy.Mode, len(s.Running), len(s.Pending))
	if s.Paused {
		status = "||  paused   " + status
	}
	if !m.cfg.Config().HideUsage && s.Spent > 0 {
		status += fmt.Sprintf("   %dt", s.Spent)
	}
	if s.Cost > 0 {
		status += fmt.Sprintf("   ~$%.4f", float64(s.Cost)/1e6)
	}
	x := r.Min.X
	row(scr, x, r.Min.Y, r.Dx(), m.styled(theme.ComponentMuted, c.Muted, false, status))
	x += ansi.StringWidth(status) + 2
	for i, name := range s.Pending {
		if x >= r.Max.X-2 || i >= 6 {
			break
		}
		text := "› " + clean(name) + " "
		row(scr, x, r.Min.Y, r.Max.X-x, paint(m.glow(float64(i)), text))
		x += ansi.StringWidth(text)
	}
	tint(scr, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), m.compBG(theme.ComponentChat, c.Surface), c.FG)
}
