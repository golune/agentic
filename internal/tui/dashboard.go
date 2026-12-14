package tui

import (
	"image"
	"math"
	"strings"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/theme"
)

type dashboardTab int

const (
	startTab dashboardTab = iota
	resumeTab
)

type dashboard struct {
	tab           dashboardTab
	cursor        [2]int
	from, changed float64
}

func (m *Model) tabPosition() float64 {
	d := m.dashboard
	if m.level() < 2 || m.motion.t < d.changed || m.motion.t-d.changed >= .24 {
		return float64(d.tab)
	}
	return d.from + (float64(d.tab)-d.from)*theme.Ease((m.motion.t-d.changed)/.24)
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
	if m.dashboard.tab == resumeTab {
		if m.editor.Value() != "" {
			m.notice = "Clear the draft or switch to Start with Tab"
			return nil
		}
		return m.command("resume", m.Sessions[i].ID)
	}
	m.create(m.agents[i])
	return nil
}

func (m *Model) layoutHome(l *layout) {
	r := l.home
	mid := r.Min.X + r.Dx()/2
	l.tabs = [2]image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y-1, mid, r.Min.Y),
		image.Rect(mid, r.Min.Y-1, r.Max.X, r.Min.Y),
	}
	if m.dashboard.tab == resumeTab {
		m.editor.Placeholder = "Enter to resume  ·  / for commands"
	}
	m.moveHome(0)
	l.first, l.stride = m.listGeometry(m.dashboard.tab, r)
}

func (m *Model) listGeometry(tab dashboardTab, r image.Rectangle) (first, stride int) {
	stride = 1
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
	names := [2]string{"Start a session", "Resume a session"}
	if r.Dx() < 34 {
		names = [2]string{"Start", "Resume"}
	}
	for i, tab := range l.tabs {
		strength := 1 - math.Abs(float64(i)-pos)
		label := names[i]
		row(scr, tab.Min.X+(tab.Dx()-len(label))/2, tab.Min.Y, tab.Dx(), bold(blend(c.Muted, c.Primary, strength), label))
	}
	if r.Min.Y > 2 {
		// Travel between the two labels without disturbing list or mouse geometry.
		w := l.tabs[0].Dx()
		x := r.Min.X + int(math.Round(pos*float64(r.Dx()-w)))
		row(scr, x, r.Min.Y-2, w, paint(m.glow(0), strings.Repeat("━", w)))
	}
	if pos == float64(m.dashboard.tab) {
		m.drawHomeList(scr, r, m.dashboard.tab)
		return
	}
	// Render adjacent lists only during the slide. Copy whole cells so a wide
	// character crossing the viewport edge never overwrites the artwork.
	w := r.Dx()
	offset := m.slideOffset()
	canvas := uv.NewScreenBuffer(2*w, r.Dy())
	m.drawHomeList(canvas, image.Rect(0, 0, w, r.Dy()), startTab)
	m.drawHomeList(canvas, image.Rect(w, 0, w*2, r.Dy()), resumeTab)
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
	if count == 0 {
		msg, hint := "No supported agents found", "Install a CLI on PATH, then run /refresh."
		if tab == resumeTab {
			msg, hint = "No sessions yet", "Tab to start a session"
		}
		row(scr, r.Min.X, r.Min.Y, r.Dx(), paint(c.FG, msg))
		if r.Dy() > 1 {
			row(scr, r.Min.X, r.Min.Y+1, r.Dx(), paint(c.Muted, hint))
		}
		return
	}

	for n := range r.Dy() / stride {
		i := first + n
		if i >= count {
			break
		}
		y := r.Min.Y + n*stride
		fg, bg, mark := c.FG, c.BG, " "
		if i == m.dashboard.cursor[tab] {
			fg, bg, mark = c.Primary, c.Selected, "›"
		}

		x, w := r.Min.X+2, r.Dx()-3
		row(scr, r.Min.X, y, 1, bold(fg, mark))
		var title, status, detail, path string
		if tab == startTab {
			a := m.agents[i]
			title, status = a.Name, string(adapters.For(a.ID).Protocol)
		} else {
			s := m.Sessions[i]
			title, status = s.Title, s.State()
			if status == "PTY" {
				status = "live"
			}
			detail = string(adapters.For(s.AgentID).Protocol) + " · " + clean(s.AgentName)
			path = clean(shortPath(s.CWD))
		}
		sw := min(len(status), w/2)
		row(scr, x, y, w-sw-1, bold(fg, clean(title)))
		row(scr, x+w-sw, y, sw, paint(c.Accent, status))
		if stride == 2 {
			detail = ansi.Truncate(detail, w/2, "…") + " · " + path
		}
		if stride >= 2 {
			row(scr, x, y+1, w, paint(c.Muted, detail))
		}
		if stride == 3 {
			row(scr, x, y+2, w, paint(c.Muted, path))
		}
		tint(scr, image.Rect(r.Min.X, y, r.Max.X, y+stride), bg, c.FG)
	}
}
