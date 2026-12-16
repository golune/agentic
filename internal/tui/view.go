package tui

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
	"github.com/golune/agentic/internal/tui/list"
)

type layout struct {
	rail                                         image.Rectangle
	side, chat, editor, menu, modal, items, home image.Rectangle
	tabs                                         [tabCount]image.Rectangle
	stride, first, sideFirst                     int
}

func (m *Model) nativeSize() (int, int) {
	w := m.width
	if !m.collapsed && w >= 76 {
		w -= min(27, w/4)
	}
	return w, m.height - 3
}
func (m *Model) resize() {
	w, h := m.width, m.height
	if w < 16 || h < 7 {
		m.inRail, m.sidebar = false, false
		m.layout = layout{}
		return
	}
	l := layout{}
	x := 1
	if rail := m.homeRail(); rail > 0 {
		x = rail + 3
	}
	if m.Active != "" && !m.collapsed && w >= 76 {
		sw := min(27, w/4)
		l.side = image.Rect(0, 1, sw, h-1)
		l.sideFirst = max(0, m.index-max(1, (h-7)/2)+1)
		x = sw + 1
		if s := m.current(); s != nil && s.Shared && w >= 98 && h >= 10 && len(s.Members) > 0 {
			l.rail = image.Rect(sw, 1, sw+min(28, w/4), h-1)
			x = l.rail.Max.X + 1
			m.participant = min(m.participant, len(s.Members)-1)
		}
	} else {
		m.sidebar = false
	}
	if l.rail.Empty() || !m.sidebar {
		m.inRail = false
	}
	m.editor.MaxHeight = min(m.cfg.Config().ComposerRows, max(1, h-7))
	m.editor.Prompt = "› "
	m.editor.MinHeight = 1
	if s := m.current(); s != nil && s.Desk.Chat && h >= 18 {
		m.editor.Prompt = " "
		m.editor.MinHeight = min(3, m.editor.MaxHeight)
	}
	m.editor.SetWidth(w - x - 3)
	height := max(1, m.editor.Height())
	l.editor = image.Rect(x, h-2-height, w-1, h-2)
	l.chat = image.Rect(x, 2, w-1, l.editor.Min.Y-1)
	if m.native() {
		l.editor = image.Rectangle{}
		l.chat = image.Rect(l.side.Dx(), 2, w, h-1)
	}
	if m.native() && l.chat != m.layout.chat {
		m.request(session.Request{Op: "resize", Width: l.chat.Dx(), Height: l.chat.Dy()})
	}
	if m.Active == "" {
		m.editor.Placeholder = "Enter to launch  ·  / for commands"
		width := min(76, w-4)
		start := max(1, (w-width)/2)
		if w >= 72 && h >= 17 && !m.matte() && !m.cfg.Config().HideArt {
			start = w/2 + 1
			width = min(w-start-2, 65)
		}
		if rail := m.homeRail(); rail > 0 {
			start = rail + 3
			width = w - start - 3
		}
		top := 2
		if h >= 17 {
			top = 8 + min(4, (h-17)/5)
			if m.matte() {
				top = 9
				if h >= 21 {
					top = 11
				}
			}
		} else if h >= 10 {
			top = 4
		}
		top = min(top, l.editor.Min.Y-2)
		l.home = image.Rect(start, top, start+width, l.editor.Min.Y-1)
		m.layoutHome(&l)
	} else {
		m.editor.Placeholder = "Send a message…"
		if s := m.current(); s != nil && s.Desk.Chat {
			m.editor.Placeholder = "Message your agent…"
		}
		if s := m.current(); s != nil && s.Shared {
			m.editor.Placeholder = "Message everyone  ·  /ask one member"
			if s.Policy.Mode == "manual" {
				m.editor.Placeholder = "@name message   ·   /mention"
			}
			if len(s.Members) == 0 {
				m.editor.Placeholder = "/add an agent…"
			}
		}
	}
	if m.menu != nil {
		y := l.editor.Min.Y - 1
		l.menu = image.Rect(x, y-min(max(1, m.menu.Len()), min(8, max(1, y-2))), min(w-1, x+64), y)
		sizeList(m.menu, l.menu)
	}
	if d := m.dialog; d != nil {
		width := min(76, w-l.side.Dx()-2)
		height := 5
		summary := m.overview(d)
		if summary != "" {
			height++
		}
		if d.items != nil {
			height += max(1, min(10, d.items.Len()))
		}
		if d.review != "" {
			height = min(h-2, 5+strings.Count(ansi.Hardwrap(d.review, width-4, true), "\n"))
		}
		if d.name == "settings" {
			height = min(h-1, 22)
		}
		height = min(h, height)
		// Adapted from Crush common.CenterRect. Center in the conversation
		// column when the sidebar is visible so it stays readable behind a picker.
		area := image.Rect(l.side.Dx(), 0, w, h)

		left, top := area.Min.X+area.Dx()/2-width/2, area.Dy()/2-height/2
		l.modal = image.Rect(left, top, left+width, top+height)
		d.field.SetWidth(width - 7)
		if summary != "" {
			top++
		}
		l.items = image.Rect(left+2, top+3, left+width-2, top+height-2)
		if d.items != nil {
			sizeList(d.items, l.items)
		}
	}
	if m.git != nil {
		width := min(104, max(16, w-2))
		height := min(38, max(6, h-2))
		left, top := (w-width)/2, (h-height)/2
		l.modal = image.Rect(left, top, left+width, top+height)
	}
	m.layout = l
}
func sizeList(l *list.FilterableList, r image.Rectangle) {
	l.SetSize(r.Dx(), r.Dy())
	l.ScrollToSelected()
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}
func shortPath(path string) string {
	if home, _ := os.UserHomeDir(); home != "" && (path == home || strings.HasPrefix(path, home+"/")) {
		return "~" + path[len(home):]
	}
	return path
}
func paint(c color.Color, s string) string { return lipgloss.NewStyle().Foreground(c).Render(s) }
func bold(c color.Color, s string) string {
	return lipgloss.NewStyle().Foreground(c).Bold(true).Render(s)
}
func draw(scr uv.Screen, r image.Rectangle, s string) {
	r = r.Intersect(scr.Bounds())
	if !r.Empty() {
		uv.NewStyledString(s).Draw(scr, r)
	}
}
func row(scr uv.Screen, x, y, w int, s string) {
	if w > 0 {
		draw(scr, image.Rect(x, y, x+w, y+1), ansi.Truncate(s, w, "…"))
	}
}
func tint(scr uv.Screen, r image.Rectangle, bg, fg color.Color) {
	r = r.Intersect(scr.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			cell := scr.CellAt(x, y)
			if cell == nil || cell.Width == 0 {
				continue
			}
			if cell.Style.Bg == nil {
				cell.Style.Bg = bg
			}
			if cell.Style.Fg == nil && cell.Content != " " {
				cell.Style.Fg = fg
			}
			cell.Link = uv.Link{}
		}
	}
}
func (m *Model) View() tea.View {
	v := tea.View{AltScreen: true, BackgroundColor: m.colors.BG, MouseMode: tea.MouseModeCellMotion}
	if m.direct() && m.AllMotion && m.Offset == 0 || m.matte() && !m.direct() && m.dialog == nil && m.git == nil && !m.layout.side.Empty() && !m.native() {
		v.MouseMode = tea.MouseModeAllMotion
	}
	if m.width <= 0 || m.height <= 0 {
		return v
	}
	var overlay func(uv.Screen, uv.Rectangle) *tea.Cursor
	if (m.dialog != nil || m.git != nil) && !m.layout.modal.Empty() {
		overlay = m.overlay
	}
	v.Content, v.Cursor = m.renderer.frame(m.width, m.height, m.reuseBackdrop, m.draw, overlay)
	if v.Cursor != nil && !image.Pt(v.Cursor.X, v.Cursor.Y).In(image.Rect(0, 0, m.width, m.height)) {
		v.Cursor = nil
	}
	return v
}
func (m *Model) draw(scr uv.Screen, b image.Rectangle) *tea.Cursor {
	c, l := m.colors, m.layout
	defer m.linkChat(scr)
	defer tint(scr, b, c.BG, c.FG)
	if l.chat.Empty() {
		row(scr, 0, 0, m.width, paint(c.Primary, "Agentic · enlarge terminal"))
		return nil
	}
	if m.motion.intro {
		m.startup(scr, b)
		if !m.matte() {
			row(scr, 1, 0, m.width-2, bold(c.Primary, m.brand(m.width-2)))
		}
		return nil
	}
	live := 0
	for _, s := range m.Sessions {
		if s.PID > 0 {
			live++
		}
	}
	right := fmt.Sprintf("%d sessions · %d live", len(m.Sessions), live)
	if len(m.Sessions) == 1 {
		right = fmt.Sprintf("1 session · %d live", live)
	}
	if len(m.Sessions) == 0 {
		right = "Local workspace"
	}
	if len(m.Rooms) > 0 {
		right = fmt.Sprintf("%d solo · %d rooms", len(m.Sessions), len(m.Rooms))
		if len(m.Rooms) == 1 {
			right = fmt.Sprintf("%d solo · 1 room", len(m.Sessions))
		}
	}
	if m.Active == "" && m.width >= 30 {
		right = m.gear() + " Settings"
		if m.width >= 52 {
			right = "F5 Manage    " + right
		}
	}
	m.toolbar(scr, right)
	footer := ""
	if s := m.current(); s != nil {
		m.drawSession(scr, s)
		footer = "Enter send   / commands   F6 tools   ^L enhance   F3 switch   F10 actions"
		if s.Busy {
			footer = "^C interrupt   F6 tools   F4 latest   F3 switch"
		}
		if m.width < 48 && !s.Busy {
			footer = "Enter send  / menu  F6 tools"
		}
		if m.native() {
			footer = "F2 commands   F3 sessions   ^T focus   F4 latest   ^Q quit"
			if m.width < 61 {
				footer = "F2 menu  F3 switch  F4 live  ^Q quit"
			}
			if m.width < 40 {
				footer = "F2 menu  F3 switch"
			}
		}
		if s.PID == 0 && !s.Shared {
			footer = "Stopped · F2 resume to relaunch"
			if s.Detail != "" {
				footer = clean(s.Detail) + " · F2 restart"
			}
		}
		if s.Shared {
			footer = "F9 participants   /ask @name   /add   ^C stop   F5 manage"
			if m.width < 64 {
				footer = "F9 agents  /ask  /add  ^C stop"
			}
		}
		if m.Terminal != nil {
			footer = "F7 detach  F2 menu  F4 live"
			if m.PendingPrompt != "" {
				footer = "F8 deliver   F7 detach   F4 live"
			} else if m.TurnToken != "" {
				footer = "F8 share reply   F7 detach   " + s.Phase
			}
		} else if s.Shared {
			for _, a := range s.Members {
				if nativeMember(a) {
					footer = "F7 terminal  " + footer
					break
				}
			}
		}
		if m.native() && m.TurnToken == "" && s.PID > 0 && m.cfg.Config().GlobalPrompt != "" {
			footer = "F8 prefix  " + footer
		} else if m.native() && m.Terminal == nil && m.PromptTicket != "" && s.PID > 0 {
			footer = "F8 prompt  " + footer
		}
		if m.sidebar {
			footer = "↑↓ navigate   Enter select   F10 actions   Esc return"
			if !l.rail.Empty() {
				footer = "→ participants   " + footer
			}
			if m.inRail {
				footer = "← sessions   ↑↓ participants   Enter ask / attach   Esc return"
			}
		}
		if s.Permission != "" {
			footer = bold(c.Warning, "Approval pending   Ctrl+P review")
			for _, q := range m.Inbox {
				if q.SessionID == s.ID && q.Kind == "question" {
					footer = bold(c.Warning, "Question pending   Ctrl+P review")
					break
				}
			}
		}
	} else {
		m.welcome(scr)
		footer = "Tab switch   ↑↓ choose   Enter open   / commands   ^N new   ^Q quit"
		if m.dashboard.tab != startTab && m.width >= 82 {
			footer += "   F10 actions"
		}
		if m.width < 72 {
			footer = "Tab switch  ↑↓ select  Enter open  / menu"
		}
	}
	if m.menu != nil {
		band := l.menu
		band.Max.X = l.editor.Max.X
		draw(scr, band, "")
		tint(scr, band, m.compBG(theme.ComponentMenu, c.BG), c.FG)
		drawPicker(scr, l.menu, m.menu)
		for y := l.menu.Min.Y; y < l.menu.Max.Y; y++ {
			mark := "▐"
			if m.reacting() && m.level() == 3 && (y+int(m.motion.t*14))%5 == 0 {
				mark = "◆"
			}
			row(scr, l.menu.Min.X-1, y, 1, paint(m.compFG(theme.ComponentBorder, m.glow(float64(y))), mark))
		}
		footer = "↑↓ choose   Tab complete   Enter run   Esc cancel   // forward"
		if m.width < 68 {
			footer = "↑↓ select   Enter run   Esc back"
		}
	}
	if m.aux.cancel != nil || m.current() != nil && m.current().Naming && m.notice == "" {
		frames := []rune("⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏")
		label := "Naming session…"
		if m.aux.cancel != nil {
			label = "Enhancing prompt   Esc cancel"
		}
		footer = bold(m.glow(0), string(frames[int(m.motion.t*9)%len(frames)])+" "+label)
	} else if m.notice != "" {
		if m.neutralNotice != "" && m.notice == m.neutralNotice {
			footer = m.styled(theme.ComponentMuted, c.Muted, false, clean(m.notice))
		} else {
			footer = m.styled(theme.ComponentWarning, c.Warning, false, clean(m.notice))
		}
	}
	if !strings.Contains(footer, "\x1b") {
		footer = m.styled(theme.ComponentFooter, m.compFG(theme.ComponentFooter, c.Muted), m.compBold(theme.ComponentFooter, false), footer)
	}
	row(scr, 2, m.height-1, m.width-3, footer)
	tint(scr, image.Rect(0, m.height-1, m.width, m.height), m.compBG(theme.ComponentFooter, c.BG), m.compFG(theme.ComponentFooter, c.Muted))
	if m.native() {
		if m.direct() && m.CursorVisible && image.Pt(m.CursorX, m.CursorY).In(image.Rect(0, 0, l.chat.Dx(), l.chat.Dy())) {
			return tea.NewCursor(l.chat.Min.X+m.CursorX, l.chat.Min.Y+m.CursorY)
		}
		return nil
	}
	r := l.editor
	panel := image.Rect(r.Min.X, r.Min.Y-1, r.Max.X, r.Max.Y+1)
	r.Min.X++
	draw(scr, r, m.editor.View())
	if s := m.current(); s != nil {
		m.metadata(scr, s, panel)
	}
	m.panel(scr, panel, m.compBG(theme.ComponentComposer, m.compBG(theme.ComponentEditor, m.transition(c.Surface, m.raised()))), c.BG, false)
	if m.sidebar {
		return nil
	}
	cur := m.editor.Cursor()
	if cur != nil {
		cur.X += r.Min.X
		cur.Y += r.Min.Y
		cur.Color = m.compFG(theme.ComponentEditor, c.Accent)
	}
	return cur
}

func (m *Model) welcome(scr uv.Screen) {
	if m.matte() {
		m.drawOverview(scr)
		m.drawDashboard(scr)
		return
	}
	r, c := m.layout.home, m.colors
	x, w, y := r.Min.X, r.Dx(), r.Min.Y
	if m.width >= 72 && m.height >= 17 && !m.matte() && !m.cfg.Config().HideArt {
		art := image.Rect(1, 1, x-2, m.layout.editor.Min.Y-1)
		m.particles(scr, art)
		if art.Dy() >= 18 && len(m.Sessions) > 0 {
			art.Max.Y -= 3
			for i, path := range m.recentDirs() {
				if i >= 2 {
					break
				}
				row(scr, 3, art.Max.Y+i, art.Dx()-4, paint(c.Muted, "↳ "+clean(shortPath(path))))
			}
		}
		m.drawArt(scr, art, m.motion.t, false)
	}
	if m.height >= 17 {
		m.logo(scr, x, y-6, w, 1)
		row(scr, x, y-3, w, paint(c.Muted, clean(shortPath(m.cwd))))
	}
	m.drawDashboard(scr)
}
func (m *Model) drawSession(scr uv.Screen, s *session.Session) {
	l, c := m.layout, m.colors
	if !l.side.Empty() {
		w := l.side.Dx()
		for i, label := range []string{"⌂ Dashboard", m.gear() + " Settings"} {
			fg := m.compFG(theme.ComponentSidebar, c.FG)
			if m.sidebar && !m.inRail && m.index == i-2 {
				fg = c.Primary
				label = "› " + label
			}
			row(scr, 1, 1+i, w-2, m.styled(theme.ComponentSidebar, fg, true, label))
		}
		section := "SESSIONS"
		if s.Desk.Chat {
			section = "CHATS    + New"
		}
		if !s.Desk.Chat && len(m.Rooms) > 0 && l.sideFirst >= len(m.Sessions) {
			section = "ROOMS"
		}
		row(scr, 2, 4, w-3, m.styled(theme.ComponentSidebar, c.Muted, true, section))
		if !s.Desk.Chat && len(m.Rooms) > 0 && l.sideFirst < len(m.Sessions) {
			y := m.sideY(len(m.Sessions)) - 1
			if y < l.side.Max.Y {
				row(scr, 2, y, w-3, m.styled(theme.ComponentSidebar, c.Muted, true, "ROOMS"))
			}
		}
		rows := m.navigation()
		for i := l.sideFirst; i < len(rows); i++ {
			y := m.sideY(i)
			if y >= l.side.Max.Y {
				break
			}
			v := rows[i]
			icon := paint(c.Muted, "○")
			if v.PID != 0 {
				icon = paint(c.Success, "●")
			}
			if v.Shared {
				icon = paint(c.Accent, "◆")
			}
			if v.Status == "error" || v.Permission != "" {
				icon = bold(c.Warning, "!")
			} else if v.Busy {
				icon = paint(m.glow(float64(i)), "◉")
				if m.level() >= 2 && !m.cfg.Config().QuietEffects {
					glyphs, fg := m.signalStyle(v.State())
					cycle := []rune(glyphs)
					icon = bold(fg, string(cycle[int(m.motion.t*9)%len(cycle)]))
				}
			}
			if !v.Busy && v.Permission == "" && v.Status != "error" {
				mark := "●"
				if v.PID == 0 {
					mark = "○"
				}
				if v.Shared {
					mark = "◆"
				}
				if v.Desk.Chat {
					mark = m.icon("chat")
				}
				if v.Desk.Pinned {
					mark = m.icon("pin")
				}
				icon = paint(m.accentOf(v), mark)
			}
			prefix := " "
			if m.sidebar && !m.inRail && i == m.index {
				prefix = bold(c.Primary, "›")
			}
			row(scr, 0, y, w-1, prefix+icon+" "+clean(session.Short(v.Title)))
			if y+1 < l.side.Max.Y {
				detail := clean(filepath.Base(v.CWD))
				if v.Shared {
					detail = fmt.Sprintf("%d agents", len(v.Members))
					if len(v.Members) == 1 {
						detail = "1 agent"
					}
				}
				row(scr, 3, y+1, w-4, paint(c.Muted, v.State()+" · "+detail))
			}
			if v.ID == s.ID || v.ID == m.RoomID || m.sidebar && !m.inRail && i == m.index {
				tint(scr, image.Rect(0, y, w, min(y+2, l.side.Max.Y)), m.transition(m.raised(), c.Selected), c.FG)
			} else if m.hover.In(l.side) && m.hover.Y >= y && m.hover.Y < y+2 {
				tint(scr, image.Rect(0, y, w, min(y+2, l.side.Max.Y)), m.surfaces().hover, c.FG)
			}
		}
		if !l.rail.Empty() {
			m.drawMembers(scr, s)
		}
		tint(scr, l.side, m.compBG(theme.ComponentSidebar, m.transition(c.BG, c.Surface)), c.FG)
	}
	r := l.chat
	title := m.styled(theme.ComponentHeader, c.Primary, true, clean(session.Short(s.Title))) + "  " + m.styled(theme.ComponentMuted, c.Muted, false, clean(s.AgentName))
	if s.Desk.Chat {
		scope := "Project"
		if s.Desk.Standalone {
			scope = "Standalone"
		}
		if s.Desk.Origin != "" {
			scope = "Linked · " + s.Desk.Origin
		}
		title = bold(m.accentOf(*s), "AgenticChat") + "   " + title + paint(c.Muted, "   /   "+clean(scope))
	}
	if s.Shared {
		title = m.styled(theme.ComponentHeader, c.Primary, true, "Room  /  "+clean(session.Short(s.Title)))
		if s.Speaker != "" {
			title += m.styled(theme.ComponentAccent, c.Accent, true, "   › "+clean(s.Speaker))
		}
		if r.Dy() < 10 {
			title += m.styled(theme.ComponentMuted, c.Muted, false, fmt.Sprintf("  %s · %d queued", s.Policy.Mode, len(s.Pending)))
		}
	}
	if m.Terminal != nil {
		room := m.RoomID
		for _, v := range m.Rooms {
			if v.ID == m.RoomID {
				room = v.Title
				break
			}
		}
		title = bold(c.Primary, clean(s.Title+" / "+room)) + paint(c.Muted, "  "+clean(s.AgentName+" · "+s.ID))
	}
	status := m.styled(theme.ComponentStatus, c.Muted, false, s.State())
	if s.State() == "failed" {
		status = bold(c.Error, "! failed")
	} else if s.State() == "approval" {
		status = bold(c.Warning, "! approval")
	} else if s.State() == "completed" {
		status = paint(c.Success, "✓ completed")
	}
	if m.native() && s.PID > 0 {
		status = m.styled(theme.ComponentStatus, c.Primary, true, "◆ PTY")
		if !m.direct() {
			status = m.styled(theme.ComponentStatus, c.Accent, true, "Agentic")
		}
	}
	if !m.cfg.Config().HideUsage && s.Structured() && s.Tokens > 0 {
		title += "  " + m.styled(theme.ComponentStatus, c.Primary, false, fmt.Sprintf("%d tok", s.Tokens))
	}
	if !m.cfg.Config().HideUsage && s.Structured() && s.Window > 0 {
		title += "  " + m.styled(theme.ComponentStatus, c.Success, false, fmt.Sprintf("%d%% ctx", s.Used*100/s.Window))
	}
	if s.PID == 0 && !s.Shared {
		status = m.styled(theme.ComponentStatus, c.Warning, false, s.Status)
	}
	if s.Initializing {
		status = m.styled(theme.ComponentStatus, c.Muted, false, "Connecting…")
	} else if s.Structured() && m.working() && m.level() > 0 {
		status = m.activityLabel(s.State())
	}
	if m.Offset+m.scroll > 0 {
		status = m.styled(theme.ComponentStatus, c.Accent, false, fmt.Sprintf("↑ %d · F4 live", m.Offset+m.scroll))
		if m.Unread {
			status = m.styled(theme.ComponentStatus, c.Warning, true, "↓ New · F4 live")
		}
	}
	width := ansi.StringWidth(status)
	row(scr, r.Min.X, 1, r.Dx()-width-1, title)
	row(scr, r.Max.X-width, 1, width, status)
	if s.Structured() {
		if s.Shared && r.Dy() >= 10 {
			m.activityBar(scr, r, *s)
			r.Min.Y++
		}
		m.drawChat(scr, r)
		if s.Shared && (s.Archived || s.State() == "offline" || s.State() == "failed") && len(m.Messages) == 0 {
			row(scr, r.Min.X, r.Min.Y, r.Dx(), paint(c.Warning, "Members offline · /restore"))
		} else if s.Shared && len(s.Members) == 0 && len(m.Messages) == 0 {
			row(scr, r.Min.X, r.Min.Y+1, r.Dx(), paint(c.Accent, "/add to launch a member · ACP, RPC or PTY"))
		}
		if len(m.Messages) == 0 && !s.Initializing && s.PID > 0 {
			row(scr, r.Min.X, r.Min.Y+1, r.Dx(), paint(c.Muted, "Ready · send a prompt to start a turn"))
		}
	} else {
		draw(scr, r, strings.Join(m.Lines, "\n"))
		m.terminalSurface(scr, r)
	}
}
func drawPicker(scr uv.Screen, r image.Rectangle, l *list.FilterableList) {
	if l.Len() == 0 {
		draw(scr, r, "  No matches")
		return
	}
	draw(scr, r, l.List.Render())
}
func (m *Model) overlay(scr uv.Screen, _ image.Rectangle) *tea.Cursor {
	if m.git != nil {
		return m.overlayGit(scr, m.layout.modal)
	}
	d, c, l := m.dialog, m.colors, m.layout
	r := l.modal
	draw(scr, r, "")
	defer m.panel(scr, r, m.compBG(theme.ComponentDialog, m.transition(c.Surface, m.surfaces().hover)), c.BG, true)
	x, y, w := r.Min.X+2, r.Min.Y+1, r.Dx()-4
	row(scr, x, y, w, m.section(d.title, w, d.items))
	if d.name == "inspect" && d.token != "" {
		lines := strings.Split(ansi.Hardwrap(d.review, w, true), "\n")
		d.offset = min(d.offset, max(0, len(lines)-(r.Dy()-4)))
		for j, line := range lines[d.offset:] {
			yy := y + 1 + j
			if yy >= r.Max.Y-2 {
				break
			}
			fg := c.FG
			switch {
			case strings.HasPrefix(line, "Context   ━"):
				fg = c.Primary
			case strings.Contains(line, "unavailable") || strings.Contains(line, "not reported"):
				fg = c.Muted
			case strings.HasPrefix(line, "Limit"):
				fg = c.Info
			}
			if j+d.offset == 0 || j+d.offset > 0 && lines[j+d.offset-1] == "" {
				row(scr, x, yy, w, bold(c.Primary, line))
				tint(scr, image.Rect(x-1, yy, x+w+1, yy+1), c.Selected, c.FG)
			} else {
				row(scr, x, yy, w, paint(fg, line))
			}
		}
		row(scr, x, r.Max.Y-2, w, paint(c.Muted, "↑↓ scroll   Esc close   /resources for CPU and memory"))
		return nil
	}
	if d.review != "" {
		lines := strings.Split(ansi.Hardwrap(d.review, w, true), "\n")
		d.offset = min(d.offset, max(0, len(lines)-(r.Dy()-4)))
		draw(scr, image.Rect(x, y+1, x+w, r.Max.Y-2), strings.Join(lines[d.offset:], "\n"))
		hint := "y approve   n decline   Esc back"
		if d.name == "confirmTurn" || d.name == "gitConfirm" {
			hint = d.hint
		}
		if d.name == "inspect" {
			hint = "↑↓ scroll   Esc close"
		}
		row(scr, x, r.Max.Y-2, w, m.styled(theme.ComponentWarning, c.Warning, false, hint))
		return nil
	}
	if !m.matte() {
		m.trails(scr, image.Rect(r.Min.X+1, r.Min.Y, r.Max.X, r.Max.Y))
	}
	if summary := m.overview(d); summary != "" {
		y++
		row(scr, x, y, w, paint(c.Muted, ansi.Truncate(clean(summary), w, "…")))
	}
	row(scr, x, y+1, w, d.field.View())
	tint(scr, image.Rect(x-1, y+1, x+w+1, y+2), c.Surface, c.FG)
	if d.items != nil {
		if d.items.Len() == 0 && d.field.Value() == "" {
			text := "No sessions yet · Ctrl+N to launch"
			if d.name == "new" {
				text = "No agents found · /refresh"
			}
			if d.name == "resources" {
				text = "Reading /proc…"
			}
			draw(scr, l.items, text)
		} else {
			drawPicker(scr, l.items, d.items)
		}
	}
	hint := "Enter select   Esc cancel"
	if d.items != nil {
		hint = "↑↓ choose   Enter select   Esc close"
	}
	if d.hint != "" {
		hint = d.hint
	}
	if d.problem != "" {
		row(scr, x, r.Max.Y-2, w, m.styled(theme.ComponentWarning, c.Warning, false, clean(d.problem)))
	} else {
		row(scr, x, r.Max.Y-2, w, m.styled(theme.ComponentMuted, c.Muted, false, hint))
	}
	cur := d.field.Cursor()
	if cur != nil {
		cur.X += x
		cur.Y += y + 1
	}
	return cur
}
func (m *Model) click(x, y int) (cmd tea.Cmd) {
	l := m.layout
	pt := image.Pt(x, y)
	if m.git != nil {
		if !pt.In(l.modal) {
			m.closeGitDashboard()
		}
		return nil
	}
	if m.dialog != nil {
		if !pt.In(l.modal) {
			m.dialog = nil
			return
		}
		if pt.In(l.items) && m.dialog.items != nil {
			if selectRow(m.dialog.items, l.items, pt) {
				if m.dialog.form != nil {
					m.formKey(tea.KeyPressMsg{Code: tea.KeyTab})
					return nil
				}
				return m.dialogKey(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
		}
		return
	}
	if s := m.current(); s != nil && s.Desk.Chat {
		if pt.In(l.side) && y == 4 {
			m.newChat(nil)
			return nil
		}
		if y == l.editor.Min.Y-1 && l.editor.Dx() >= 50 && m.height >= 15 {
			dx := x - l.editor.Min.X
			switch {
			case dx >= 2 && dx < 11:
				return m.command("attach", "")
			case dx >= 13 && dx < 23:
				return m.command("access", "")
			case dx >= 25 && dx < 37:
				return m.command("coordinate", "")
			case dx >= l.editor.Dx()-9 && dx < l.editor.Dx():
				m.sidebar = false
				return m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
		}
	}
	if rail := m.homeRail(); rail > 0 && x < rail && y >= 13 && y < m.height-4 {
		if i := (y - 13) / 2; i < len(m.recent) {
			m.selectSession(m.recent[i].ID)
		}
		return nil
	}
	if op := m.controlsAt(x, y); op != "" {
		return m.command(op, "")
	}

	if m.menu != nil && pt.In(l.menu) {
		if selectRow(m.menu, l.menu, pt) {
			return m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		}
		return
	}
	if m.Active == "" && y == 0 && m.width >= 52 && x >= m.width-26 && x < m.width-13 {
		return m.command("manage", "")
	}
	if m.Active == "" && y == 0 && x >= m.width-13 && m.width >= 30 {
		return m.command("settings", "")
	}
	if m.Active == "" && m.menu == nil {
		for i, r := range l.tabs {
			if pt.In(r) {
				m.switchTab(dashboardTab(i))
				return nil
			}
		}
		if pt.In(l.home) {
			// Do not open a different session underneath a departing row.
			if dashboardTab((x-l.home.Min.X+m.slideOffset())/l.home.Dx()) != m.dashboard.tab {
				return nil
			}
			n := (y - l.home.Min.Y) / l.stride
			i := l.first + n
			if n < l.home.Dy()/l.stride && i < m.homeCount(m.dashboard.tab) {
				m.dashboard.cursor[m.dashboard.tab] = i
				if m.editor.Value() == "" {
					return m.openHome()
				}
			}
			return nil
		}
	}
	if pt.In(l.chat) && m.native() {
		m.sidebar = false
		return nil
	}
	if pt.In(l.side) && y == 1 {
		return m.command("dashboard", "")
	}
	if pt.In(l.side) && y == 2 {
		return m.command("settings", "")
	}
	if pt.In(l.rail) {
		s := m.current()
		if y < 3 {
			return m.command("members", "")
		}
		i := m.railFirst() + (y-3)/3
		if i < len(s.Members) {
			m.participant = i
			return m.command("ask", s.Members[i].Name)
		}
		return nil
	}
	if pt.In(l.side) && y >= 5 {
		if v, ok := m.sideHit(y); ok {
			m.selectSession(v.ID)
		}
	} else if pt.In(l.editor) {
		m.sidebar = false

	}
	return nil
}
func selectRow(l *list.FilterableList, r image.Rectangle, p image.Point) bool {
	i, _ := l.ItemIndexAtPosition(p.X-r.Min.X, p.Y-r.Min.Y)
	if i >= 0 {
		l.SetSelected(i)
		return true
	}
	return false
}
