package tui

import (
	"fmt"
	"image"
	"math"
	"strings"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
)

type dashboardTab int

const (
	startTab dashboardTab = iota
	resumeTab
	sharedTab
	tabCount
)

type dashboard struct {
	tab           dashboardTab
	cursor        [tabCount]int
	from, changed float64
}

func (m *Model) tabPosition() float64 {
	d := m.dashboard
	if m.level() < 2 || m.motion.t < d.changed || m.motion.t-d.changed >= transitionSeconds {
		return float64(d.tab)
	}
	return d.from + (float64(d.tab)-d.from)*theme.Ease((m.motion.t-d.changed)/transitionSeconds)
}

func (m *Model) switchTab(tab dashboardTab) {
	if m.dashboard.tab == tab {
		return
	}
	m.dashboard.from = m.tabPosition()
	m.dashboard.changed = m.motion.t
	m.dashboard.tab = tab
	m.notice = ""
}

func (m *Model) homeCount(tab dashboardTab) int {
	if tab == sharedTab {
		return len(m.Rooms) + 1
	}
	if tab == resumeTab {
		return len(m.Sessions)
	}
	return len(m.agents)
}

func (m *Model) moveHome(delta int) {
	i := &m.dashboard.cursor[m.dashboard.tab]
	*i = max(0, min(*i+delta, m.homeCount(m.dashboard.tab)-1))
}

func (m *Model) openHome() tea.Cmd {
	i := m.dashboard.cursor[m.dashboard.tab]
	if i >= m.homeCount(m.dashboard.tab) {
		return nil
	}
	if m.dashboard.tab == sharedTab {
		if m.editor.Value() != "" {
			m.notice = "Clear the draft before opening a room"
			return nil
		}
		if i == 0 {
			return m.command("room", "")
		}
		m.selectSession(m.Rooms[i-1].ID)
		return nil
	}
	if m.dashboard.tab == resumeTab {
		if m.editor.Value() != "" {
			m.notice = "Clear the draft or switch to Start with Tab"
			return nil
		}
		if m.Sessions[i].Desk.Archived {
			m.actions(m.Sessions[i])
			return nil
		}
		return m.command("resume", m.Sessions[i].ID)
	}
	m.create(m.agents[i])
	return nil
}

func (m *Model) layoutHome(l *layout) {
	r := l.home
	for i := range l.tabs {
		l.tabs[i] = image.Rect(r.Min.X+r.Dx()*i/3, r.Min.Y-1, r.Min.X+r.Dx()*(i+1)/3, r.Min.Y)
	}
	if r.Dx() >= 34 && r.Dx() < 48 {
		l.tabs[0].Max.X = r.Min.X + 16
		l.tabs[1].Min.X = r.Min.X + 16
		l.tabs[1].Max.X = r.Min.X + 16 + (r.Dx()-16)/2
		l.tabs[2].Min.X = l.tabs[1].Max.X
	}
	if m.dashboard.tab == sharedTab {
		m.editor.Placeholder = "Enter open  ·  /room create  ·  /rooms"
	}
	if m.dashboard.tab == resumeTab {
		m.editor.Placeholder = "Enter to resume  ·  / for commands"
	}
	m.moveHome(0)
	l.first, l.stride = m.listGeometry(m.dashboard.tab, r)
}

func (m *Model) listGeometry(tab dashboardTab, r image.Rectangle) (first, stride int) {
	stride = 1
	if tab == sharedTab && r.Dy() >= 4 {
		stride = 2
	}
	if tab == resumeTab {
		stride = 2
		if r.Dx() < 38 {
			stride = 3
		}
		stride = min(stride, r.Dy())
	}
	return max(0, m.dashboard.cursor[tab]-r.Dy()/stride+1), stride
}

func (m *Model) slideOffset() int {
	return int(math.Round(m.tabPosition() * float64(m.layout.home.Dx())))
}

func (m *Model) drawDashboard(scr uv.Screen) {
	l, c := m.layout, m.colors
	r := l.home
	pos := m.tabPosition()
	names := [3]string{"Start a session", "Resume a session", "Shared sessions"}
	if r.Dx() < 51 {
		names = [3]string{"Start a session", "Resume", "Shared"}
	}
	if r.Dx() < 34 {
		names = [3]string{"Start", "Resume", "Shared"}
		if r.Dx() < 19 {
			names = [3]string{"New", "Back", "Rooms"}
		}
	}
	for i, tab := range l.tabs {
		strength := max(0, 1-math.Abs(float64(i)-pos))
		label := names[i]
		color := blend(c.Muted, c.Primary, strength)
		if m.styles[theme.ComponentTabs].Set {
			color = c.Muted
			if i == int(m.dashboard.tab) {
				color = c.Primary
			}
		}
		row(scr, tab.Min.X+max(0, (tab.Dx()-len(label))/2), tab.Min.Y, tab.Dx(), m.styled(theme.ComponentTabs, color, true, label))
		if m.matte() {
			tint(scr, tab, blend(c.Surface, c.Selected, strength), c.FG)
		}
	}
	if !m.matte() && r.Min.Y > 2 {
		a, b := l.tabs[int(pos)], l.tabs[int(math.Ceil(pos))]
		mix := func(x, y int) int { return x + int(math.Round((pos-math.Floor(pos))*float64(y-x))) }
		w, x := mix(a.Dx(), b.Dx()), mix(a.Min.X, b.Min.X)
		row(scr, x, r.Min.Y-2, w, paint(m.compFG(theme.ComponentBorder, m.glow(0)), strings.Repeat("━", w)))
	}
	if pos == float64(m.dashboard.tab) {
		m.drawHomeList(scr, r, m.dashboard.tab)
		return
	}
	// Render adjacent lists only during the slide. Copy whole cells so a wide
	// character crossing the viewport edge never overwrites the artwork.
	w := r.Dx()
	offset := m.slideOffset()
	canvas := uv.NewScreenBuffer(3*w, r.Dy())
	m.drawHomeList(canvas, image.Rect(0, 0, w, r.Dy()), startTab)
	m.drawHomeList(canvas, image.Rect(w, 0, w*2, r.Dy()), resumeTab)
	m.drawHomeList(canvas, image.Rect(2*w, 0, 3*w, r.Dy()), sharedTab)
	for y := range r.Dy() {
		for x := range w {
			cell := canvas.CellAt(offset+x, y)
			if cell != nil && cell.Width > 0 && x+cell.Width <= w {
				scr.SetCell(r.Min.X+x, r.Min.Y+y, cell)
			}
		}
	}
}

func (m *Model) drawHomeList(scr uv.Screen, r image.Rectangle, tab dashboardTab) {
	first, stride := m.listGeometry(tab, r)
	c := m.colors
	count := m.homeCount(tab)
	listFG := m.compFG(theme.ComponentList, c.FG)
	listBG := m.compBG(theme.ComponentList, c.BG)
	mutedFG := m.compFG(theme.ComponentMuted, c.Muted)
	if count == 0 {
		msg, hint := "No supported agents found", "Install a CLI on PATH, then run /refresh."
		if tab == resumeTab {
			msg, hint = "No sessions yet", "Tab to start a session"
		}
		row(scr, r.Min.X, r.Min.Y, r.Dx(), m.styled(theme.ComponentList, listFG, false, msg))
		if r.Dy() > 1 {
			row(scr, r.Min.X, r.Min.Y+1, r.Dx(), m.styled(theme.ComponentMuted, mutedFG, false, hint))
		}
		return
	}

	for n := range r.Dy() / stride {
		i := first + n
		if i >= count {
			break
		}
		y := r.Min.Y + n*stride
		fg, bg, mark := listFG, listBG, " "
		selected := i == m.dashboard.cursor[tab]
		if selected {
			fg, bg, mark = m.compFG(theme.ComponentSelected, c.Primary), m.compBG(theme.ComponentSelected, c.Selected), "›"
		}

		x, w := r.Min.X+2, r.Dx()-3
		markStyle := theme.ComponentList
		if selected {
			markStyle = theme.ComponentSelected
		}
		row(scr, r.Min.X, y, 1, m.styled(markStyle, fg, true, mark))
		var title, status, detail, path string
		switch tab {
		case startTab:
			a := m.agents[i]
			title, status = a.Name, string(adapters.For(a.ID).Protocol)
		case sharedTab:
			title, status = "+ New shared session", "Create"
			detail, path = "F5 Manage", "select room"
			if i > 0 {
				s := m.Rooms[i-1]
				title, status = session.Short(s.Title)+" · "+s.Policy.Mode, s.State()
				detail = fmt.Sprintf("%d active · %d queued", len(s.Running), len(s.Pending))
				path = clean(roomLabel(s))
				if len(s.Running) > 0 {
					path = clean(s.Speaker) + " · " + path
				}
			}
		default:
			s := m.Sessions[i]
			title, status = session.Short(s.Title), s.State()
			if s.Desk.Archived {
				status = "archived"
			}
			fg = m.accentOf(s)
			if status == "PTY" {
				status = "live"
			}
			detail = string(adapters.For(s.AgentID).Protocol) + " · " + clean(s.AgentName)
			if adapters.IsCustom(s.AgentID) {
				detail = string(adapters.For(s.AgentID).Protocol) + " · Custom · " + clean(s.AgentName)
			}
			path = clean(shortPath(s.CWD))
		}
		comp := theme.ComponentList
		if selected {
			comp = theme.ComponentSelected
		}
		sw := min(len(status), w/2)
		row(scr, x, y, w-sw-1, m.styled(comp, fg, true, clean(title)))
		row(scr, x+w-sw, y, sw, m.styled(theme.ComponentAccent, m.compFG(theme.ComponentAccent, c.Accent), false, status))
		if stride == 2 {
			detail = ansi.Truncate(detail, w/2, "…") + " · " + path
		}
		if stride >= 2 {
			row(scr, x, y+1, w, m.styled(theme.ComponentMuted, mutedFG, false, detail))
		}
		if stride == 3 {
			row(scr, x, y+2, w, m.styled(theme.ComponentMuted, mutedFG, false, path))
		}
		tint(scr, image.Rect(r.Min.X, y, r.Max.X, y+stride), bg, fg)
	}
}
