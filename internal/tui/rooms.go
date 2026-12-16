package tui

import (
	"fmt"
	"image"
	"slices"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
)

func (m *Model) navigation() []session.Session {
	if s := m.current(); s != nil && s.Desk.Chat {
		var rows []session.Session
		for _, v := range m.Sessions {
			if v.Desk.Chat && (!v.Desk.Archived || s.ID == v.ID) {
				rows = append(rows, v)
			}
		}
		return rows
	}
	return m.sideRows()
}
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
		m.request(session.Request{Op: "room", Text: arg, CWD: m.cwd, Defaults: &defaults})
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
				opts = append(opts, choice{a.Name, fmt.Sprintf("%s  ·  %s  ·  %s%s  ·  %s  ·  %s", a.Name, a.State, string(adapters.For(a.AgentID).Protocol)+" "+a.Profile.Role+" "+a.Agent, kind, a.Model, shortPath(a.CWD))})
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
		who = strings.TrimPrefix(who, "@")
		var matches []session.Member
		for _, a := range r.Members {
			if strings.EqualFold(a.Name, who) {
				matches = []session.Member{a}
				break
			}
			if who != "" && strings.HasPrefix(strings.ToLower(a.Name), strings.ToLower(who)) {
				matches = append(matches, a)
			}
		}
		if len(matches) != 1 {
			m.notice = "Unknown or ambiguous participant · /members"
			return
		}
		member := matches[0]
		who = member.Name
		if strings.TrimSpace(body) == "" {
			if name != "relay" && nativeMember(member) {
				if member.PID == 0 {
					m.notice = "Terminal offline · /restore"
					return
				}
				m.openTerminal(who)
				return
			}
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
		q := session.Request{Op: "send", ID: r.ID, Target: who, Text: body, Relay: name == "relay"}
		if nativeMember(member) && name == "ask" {
			m.SaveDraft()
			q.Attach = true
			q.Width, q.Height = m.nativeSize()
		}
		m.request(q)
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

func (m *Model) moveParticipant(delta int) {
	m.participant = max(0, min(m.participant+delta, len(m.current().Members)-1))
}
func (m *Model) railFirst() int { return max(0, m.participant-max(1, (m.layout.rail.Dy()-2)/3)+1) }

func (m *Model) drawMembers(scr uv.Screen, s *session.Session) {
	r, c := m.layout.rail, m.colors
	x, w := r.Min.X+1, r.Dx()-2
	row(scr, x, 1, w, m.section("PARTICIPANTS   F9", w, nil))
	row(scr, x, 2, w, paint(c.Muted, "Enter to ask / attach"))
	for i := m.railFirst(); i < len(s.Members); i++ {
		y := 3 + 3*(i-m.railFirst())
		if y >= r.Max.Y {
			break
		}
		a := s.Members[i]
		state, fg := a.State, c.Muted
		if a.Profile.Muted {
			state = "muted"
		} else if slices.Contains(s.Pending, a.Name) && !slices.Contains(s.Running, a.Name) {
			state = "queued"
		}
		if state == "approval" || state == "deliver" || state == "review" {
			fg = c.Warning
			state = "! " + state
		}
		if state == "failed" {
			fg = c.Error
		}
		if state == "completed" {
			fg = c.Success
		}
		mark := " "
		if a.Profile.Avatar != "" {
			mark = a.Profile.Avatar
		}
		if m.inRail && m.participant == i {
			mark = "›"
		} else if slices.Contains(s.Running, a.Name) {
			mark = "●"
		}
		role := a.Profile.Role
		if role == "" {
			role = a.Agent
		}
		if a.PID == 0 && a.Assignment == "" {
			a.Assignment = "Offline · /restore"
		}
		if a.Assignment == "" && a.Model != "" && a.Model != "default" {
			a.Assignment = a.Model
		}
		if a.Assignment != "" && y+2 < r.Max.Y {
			row(scr, x+2, y+2, w-2, paint(c.Muted, clean(a.Assignment)))
		}
		sw := min(w-4, ansi.StringWidth(state))
		row(scr, x, y, w-sw-1, bold(accent(a.Profile.Color, c.Primary), clean(mark+" "+a.Name)))
		row(scr, x+w-sw, y, sw, paint(fg, state))
		if y+1 < r.Max.Y {
			row(scr, x+2, y+1, w-2, paint(c.Muted, clean(string(adapters.For(a.AgentID).Protocol)+" · "+role)))
		}
		if m.inRail && m.participant == i {
			tint(scr, image.Rect(x-1, y, r.Max.X, min(r.Max.Y, y+2)), c.Selected, c.FG)
		}
	}
	tint(scr, r, m.raised(), c.FG)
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
