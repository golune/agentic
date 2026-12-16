package tui

import (
	"fmt"
	"image"
	"strings"
	"time"

	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
)

func (m *Model) contextAt(pt image.Point) {
	l := m.layout
	if d := m.dialog; d != nil && d.items != nil && pt.In(l.items) {
		if d.sessionList || d.name == "sessions" || d.name == "switch" || d.name == "processes" || d.name == "resume" {
			if selectRow(d.items, l.items, pt) {
				if item, ok := d.items.SelectedItem().(*CompletionItem); ok {
					for _, s := range m.sideRows() {
						if s.ID == item.Value() {
							m.actions(s)
							return
						}
					}
				}
			}
		}
	}
	if m.dialog != nil || m.git != nil || m.menu != nil {
		return
	}
	switch {
	case pt.X < m.homeRail() && pt.Y >= 13 && pt.Y < m.height-4:
		if i := (pt.Y - 13) / 2; i < len(m.recent) {
			m.actions(m.recent[i])
		}
	case pt.In(l.side) && pt.Y >= 5:
		if v, ok := m.sideHit(pt.Y); ok {
			m.actions(v)
		}
	case m.Active == "" && pt.In(l.home) && l.stride > 0 && dashboardTab((pt.X-l.home.Min.X+m.slideOffset())/l.home.Dx()) == m.dashboard.tab:
		n := (pt.Y - l.home.Min.Y) / l.stride
		i := l.first + n
		if n >= l.home.Dy()/l.stride || i >= m.homeCount(m.dashboard.tab) {
			return
		}
		switch m.dashboard.tab {
		case resumeTab:
			m.actions(m.Sessions[i])
		case sharedTab:
			if i > 0 {
				m.actions(m.Rooms[i-1])
			}
		}
	case pt.Y == 1 && pt.X >= l.chat.Min.X && m.current() != nil:
		if m.RoomID == "" {
			m.actions(*m.current())
		} else {
			m.activeActions()
		}
	}
}

func (m *Model) activeActions() {
	if m.sidebar && !m.inRail && m.index >= 0 && m.index < len(m.navigation()) {
		m.actions(m.navigation()[m.index])
		return
	}
	if m.RoomID != "" {
		for _, r := range m.Rooms {
			if r.ID == m.RoomID {
				m.actions(r)
				return
			}
		}
	}
	if s := m.current(); s != nil {
		m.actions(*s)
		return
	}
	i := m.dashboard.cursor[m.dashboard.tab]
	if m.dashboard.tab == resumeTab && i >= 0 && i < len(m.Sessions) {
		m.actions(m.Sessions[i])
		return
	}
	if m.dashboard.tab == sharedTab && i > 0 && i <= len(m.Rooms) {
		m.actions(m.Rooms[i-1])
		return
	}
	m.notice = "Select a saved session or room"
}

// Bind every callback to the original immutable ID, even if rows reorder.
func (m *Model) actions(s session.Session) {
	title := clean(session.Short(s.Title))
	kind := "Session"
	opts := []choice{{"open", "Open"}, {"usage", "Usage and process details"}, {"rename", "Rename"}}
	if s.Shared {
		kind = "Room"
		opts = append(opts, choice{"activity", "Inspect collaboration timeline"}, choice{"duplicate", "Duplicate settings"}, choice{"restore", "Start offline members"}, choice{"archive", "Archive and stop members"}, choice{"disband", "Remove room and stop members…"})
	} else {
		if s.Desk.Archived {
			opts = append(opts, choice{"unarchive", "Unarchive"})
		} else if s.PID == 0 {
			opts = append(opts, choice{"resume", "Resume session"})
		} else {
			opts = append(opts, choice{"stop", "Stop process · keep session"})
		}
		if !s.Desk.Archived {
			opts = append(opts, choice{"restart", "Restart with fresh history…"})
		}
		opts = append(opts, choice{"clear", "Clear transcript…"}, choice{"forget", "Remove session and stop process…"})
	}
	pin := "Pin"
	if s.Desk.Pinned {
		pin = "Unpin"
	}
	opts = append(opts, choice{"pin", pin}, choice{"accent", "Session color"}, choice{"chat", "Open AgenticChat from here"})
	if !s.Shared {
		if !s.Desk.Archived {
			opts = append(opts, choice{"shelve", "Archive and stop…"})
		}
		if s.Structured() {
			opts = append(opts, choice{"access", "Permission mode"})
		}
	}
	m.choose(kind+"   /   "+title, opts, func(op string) {
		send := func(text string) { m.request(session.Request{ID: s.ID, Op: op, Text: text}) }
		switch op {
		case "pin", "unarchive":
			send("")
		case "accent":
			var colors []choice
			for _, name := range session.Accents {
				colors = append(colors, choice{name, mark(name == s.Desk.Accent) + name})
			}
			m.choose("Session color", colors, send)
		case "chat":
			m.newChat(&s)
		case "access":
			m.access(s)
		case "open":
			m.selectSession(s.ID)
		case "usage":
			m.usage(s.ID)
		case "rename", "duplicate":
			initial := title
			if op == "duplicate" {
				initial += " copy"
			}
			m.inputValue(kind+"   /   "+op, initial, func(text string) {
				if strings.TrimSpace(text) != "" {
					send(text)
				}
			})
		case "resume":
			m.selectSession(s.ID)
			send("")
		case "activity", "restore":
			send("")
		default:
			warning := map[string]string{"shelve": "Stop process and archive session", "forget": "Stop and permanently remove session and local transcript", "disband": "Stop all members and remove room and local transcript", "clear": "Erase local transcript", "restart": "Discard history and start a new process", "archive": "Stop all members and archive room", "stop": "Stop process and keep session"}[op]
			m.choose(warning+" · "+title, []choice{{"back", "Cancel"}, {"yes", "Confirm · " + warning}}, func(answer string) {
				if answer == "yes" {
					send("")
				}
			})
		}
	})
}

func usageText(s session.Session) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s   ·   %s\n%s\n", clean(session.Short(s.Title)), s.State(), clean(shortPath(s.CWD)))
	fmt.Fprintf(&b, "Created   %s   ·   Opened   %s\nLast turn   %s   ·   %s\n", dateOf(s.Desk.Created), dateOf(s.Desk.Opened), dateOf(s.Desk.Last), s.Desk.Accent)
	if s.Naming {
		b.WriteString("Generating title…\n")
	} else if s.NameNote != "" {
		b.WriteString(clean(s.NameNote) + "\n")
	}
	report := func(name, id, model, state string, pid int, tokens, used, window int64, limits session.LimitsSnapshot) {
		if model == "" {
			model = "agent default"
		}
		if name == "" {
			name = id
		}
		fmt.Fprintf(&b, "\n%s   ·   %s   ·   %s\n%s", clean(name), adapters.For(id).Protocol, clean(model), state)
		if pid > 0 {
			fmt.Fprintf(&b, "   PID %d", pid)
		}
		b.WriteString("\n")
		if adapters.For(id).Protocol == adapters.Native {
			b.WriteString("Usage unavailable · native terminal\n")
			return
		}
		if tokens > 0 {
			scope := "Thread"
			if adapters.For(id).Protocol == adapters.ACP {
				scope = "Last turn"
			}
			fmt.Fprintf(&b, "%s tokens   %d\n", scope, tokens)
		} else {
			b.WriteString("Tokens   not reported\n")
		}
		if window > 0 && used >= 0 {
			ratio := float64(used) / float64(window)
			n := min(16, int(min(1.0, ratio)*16))
			fmt.Fprintf(&b, "Context   %s%s  %.0f%%   %d / %d\n", strings.Repeat("━", n), strings.Repeat("·", 16-n), ratio*100, used, window)
		} else {
			b.WriteString("Context   not reported\n")
		}
		for _, v := range []session.LimitWindow{limits.Primary, limits.Secondary} {
			if v.UsedPercent == nil || *v.UsedPercent < 0 || *v.UsedPercent > 100 {
				continue
			}
			fmt.Fprintf(&b, "Limit   %.0f%% left", 100-*v.UsedPercent)
			if v.WindowDurationMins > 0 {
				fmt.Fprintf(&b, "   %d min", v.WindowDurationMins)
			}
			if v.ResetsAt > 0 {
				fmt.Fprintf(&b, "   resets %s", time.Unix(v.ResetsAt, 0).Local().Format("Jan 2 15:04"))
			}
			b.WriteString("\n")
		}
	}
	if s.Shared {
		fmt.Fprintf(&b, "Room   %s   ·   %d active   ·   %d queued\nCycle   %d reported tokens", s.Policy.Mode, len(s.Running), len(s.Pending), s.Spent)
		if s.Policy.Tokens > 0 {
			fmt.Fprintf(&b, " / %d", s.Policy.Tokens)
		}
		if s.Cost > 0 {
			fmt.Fprintf(&b, "   ~$%.4f", float64(s.Cost)/1e6)
		}
		b.WriteString("\n")
		for _, a := range s.Members {
			report(a.Name, a.AgentID, a.Model, a.State, a.PID, a.Tokens, a.Used, a.Window, a.Limits)
		}
	} else {
		report(s.AgentName, s.AgentID, s.Model, s.State(), s.PID, s.Tokens, s.Used, s.Window, s.Limits)
	}
	return strings.TrimSpace(b.String())
}
func (m *Model) usage(id string) {
	for _, s := range m.sideRows() {
		if s.ID == id {
			m.inspect(usageText(s))
			m.dialog.title = "Usage   /   Last reported"
			m.dialog.token = id
			return
		}
	}
	m.notice = "Session unavailable"
}
