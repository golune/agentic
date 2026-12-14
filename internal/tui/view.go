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
	"github.com/kilocode/agentic/internal/adapters"
	"github.com/kilocode/agentic/internal/session"
	"github.com/kilocode/agentic/internal/tui/list"
	"github.com/kilocode/agentic/internal/tui/style"
)

type layout struct {
	side, chat, editor, menu, modal, items, home image.Rectangle
	first, sideFirst                             int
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
		m.layout = layout{}
		return
	}
	l := layout{}
	x := 1
	if m.Active != "" && !m.collapsed && w >= 76 {
		sw := min(27, w/4)
		l.side = image.Rect(0, 1, sw, h-1)
		l.sideFirst = max(0, m.index-max(1, (h-4)/2)+1)
		x = sw + 1
	} else {
		m.sidebar = false
	}
	m.editor.MaxHeight = min(4, max(1, h-7))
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
		width := min(62, w-4)
		start := max(1, (w-width)/2)
		if w >= 72 && h >= 17 {
			start = w/2 + 1
			width = min(w-start-2, 65)
		}
		top := 2
		if h >= 17 {
			top = 8 + min(4, (h-17)/5)
		} else if h >= 10 {
			top = 4
		}
		l.home = image.Rect(start, top, start+width, l.editor.Min.Y-1)
		l.first = max(0, m.home-max(1, l.home.Dy())+1)
	} else {
		m.editor.Placeholder = "Send a message…"
	}
	if m.menu != nil {
		y := l.editor.Min.Y - 1
		l.menu = image.Rect(x, y-min(max(1, m.menu.Len()), min(8, max(1, y-2))), min(w-1, x+64), y)
		sizeList(m.menu, l.menu)
	}
	if d := m.dialog; d != nil {
		width := min(68, w-l.side.Dx()-2)
		height := 5
		if d.items != nil {
			height += max(1, min(10, d.items.Len()))
		}
		if d.review != "" {
			height = min(h-2, 5+strings.Count(ansi.Hardwrap(d.review, width-4, true), "\n"))
		}
		height = min(h, height)
		// Adapted from Crush common.CenterRect. Center in the conversation
		// column when the sidebar is visible so it stays readable behind a picker.
		area := image.Rect(l.side.Dx(), 0, w, h)

		left, top := area.Min.X+area.Dx()/2-width/2, area.Dy()/2-height/2
		l.modal = image.Rect(left, top, left+width, top+height)
		d.field.SetWidth(width - 7)
		l.items = image.Rect(left+2, top+3, left+width-2, top+height-2)
		if d.items != nil {
			sizeList(d.items, l.items)
		}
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
	if m.direct() && m.AllMotion && m.Offset == 0 {
		v.MouseMode = tea.MouseModeAllMotion
	}
	if m.width <= 0 || m.height <= 0 {
		return v
	}
	var overlay func(uv.Screen, uv.Rectangle) *tea.Cursor
	if m.dialog != nil && !m.layout.modal.Empty() {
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
	defer tint(scr, b, c.BG, c.FG)
	if l.chat.Empty() {
		row(scr, 0, 0, m.width, paint(c.Primary, "Agentic · enlarge terminal"))
		return nil
	}
	if m.motion.intro {
		m.startup(scr, b)
		return nil
	}
	brand := style.ApplyBoldForegroundGrad(lipgloss.NewStyle(), "◆ Agentic", m.glow(0), m.glow(3.14))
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
	row(scr, 2, 0, m.width-3, brand)
	if m.width > ansi.StringWidth(right)+16 {
		row(scr, m.width-2-ansi.StringWidth(right), 0, ansi.StringWidth(right), paint(c.Muted, right))
	}
	if m.width >= 60 {
		n := min(24, m.width-43)
		row(scr, 15, 0, n, m.wave(n))
		if m.motion.energy > 0 && m.level() >= 2 {
			row(scr, 16+n, 0, 6, paint(m.glow(0), "✦ ♪ ✦"))
		}
	}
	tint(scr, image.Rect(0, 0, m.width, 1), c.Surface, c.FG)
	footer := ""
	if s := m.current(); s != nil {
		m.drawSession(scr, s)
		footer = "/ commands   F3 sessions   F6 tools   Ctrl+C interrupt   ^Q quit"
		if m.native() {
			footer = "F2 commands   F3 sessions   ^T focus   F4 latest   ^Q quit"
			if m.width < 61 {
				footer = "F2 menu  F3 switch  F4 live  ^Q quit"
			}
			if m.width < 40 {
				footer = "F2 menu  F3 switch"
			}
		}
		if s.PID == 0 {
			footer = "Stopped · F2 resume to relaunch"
			if s.Detail != "" {
				footer = clean(s.Detail) + " · F2 restart"
			}
		}
		if m.sidebar {
			footer = "Agentic   ↑↓ navigate   Enter select   Esc return"
		}
		if s.Permission != "" {
			footer = bold(c.Warning, "Approval pending   Ctrl+P review")
		}
	} else {
		m.welcome(scr)
		footer = "↑↓ choose   Enter open   / commands   Ctrl+N new   Ctrl+Q quit"
		if m.width < 66 {
			footer = "↑↓ select   Enter open   / menu   ^Q quit"
		}
	}
	if m.menu != nil {
		band := l.menu
		band.Max.X = l.editor.Max.X
		draw(scr, band, "")
		tint(scr, band, c.BG, c.FG)
		drawPicker(scr, l.menu, m.menu)
		for y := l.menu.Min.Y; y < l.menu.Max.Y; y++ {
			row(scr, l.menu.Min.X-1, y, 1, paint(m.glow(float64(y)), "▐"))
		}
		footer = "↑↓ choose   Tab complete   Enter run   Esc cancel   // forward"
		if m.width < 68 {
			footer = "↑↓ select   Enter run   Esc back"
		}
	}
	if m.notice != "" {
		footer = paint(c.Warning, clean(m.notice))
	}
	row(scr, 2, m.height-1, m.width-3, footer)
	tint(scr, image.Rect(0, m.height-1, m.width, m.height), c.BG, c.Muted)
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
	bar := m.glow(1)
	if m.sidebar {
		bar = c.Muted
	}
	for y := panel.Min.Y; y < panel.Max.Y; y++ {
		row(scr, panel.Min.X, y, 1, paint(bar, "▌"))
	}
	tint(scr, panel, c.Surface, c.FG)
	if m.sidebar {
		return nil
	}
	cur := m.editor.Cursor()
	if cur != nil {
		cur.X += r.Min.X
		cur.Y += r.Min.Y
		cur.Color = c.Accent
	}
	return cur
}

func (m *Model) welcome(scr uv.Screen) {
	r, c := m.layout.home, m.colors
	x, w, y := r.Min.X, r.Dx(), r.Min.Y
	if m.width >= 72 && m.height >= 17 {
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
	if m.height >= 10 {
		row(scr, x, y-1, w, bold(c.Primary, "Start a session")+paint(c.Muted, "   /refresh to scan"))
	}
	if len(m.agents)+len(m.Sessions) == 0 {
		row(scr, x, y, w, "No supported agents found")
		if r.Dy() > 1 {
			row(scr, x, y+1, w, paint(c.Muted, "Install a CLI on PATH, then run /refresh."))
		}
	}
	for i := r.Min.Y; i < r.Max.Y; i++ {
		idx := i - r.Min.Y + m.layout.first
		if idx >= len(m.agents)+len(m.Sessions) {
			break
		}
		var title, hint string
		if idx < len(m.agents) {
			a := m.agents[idx]
			title = a.Name
			hint = string(adapters.For(a.ID).Protocol)
			if w <= 24 {
				title = hint + " " + title
			}
		} else {
			s := m.Sessions[idx-len(m.agents)]
			title = s.Title
			hint = "recent · " + filepath.Base(s.CWD)
			if s.PID != 0 {
				hint = "live · " + filepath.Base(s.CWD)
			}
		}
		prefix := "  "
		bg := c.BG
		fg := c.FG
		if idx == m.home {
			prefix = "› "
			bg = c.Selected
			fg = c.Primary
		}
		line := bold(fg, clean(title))
		if w > 24 {
			line += strings.Repeat(" ", max(2, min(24, w-9)-ansi.StringWidth(line))) + paint(c.Muted, clean(hint))
		}
		row(scr, x, i, w, paint(fg, " "+prefix)+line)
		tint(scr, image.Rect(x, i, x+w, i+1), bg, c.FG)
	}
}
func (m *Model) drawSession(scr uv.Screen, s *session.Session) {
	l, c := m.layout, m.colors
	if !l.side.Empty() {
		w := l.side.Dx()
		row(scr, 2, 2, w-3, bold(c.Muted, "SESSIONS"))
		for i := l.sideFirst; i < len(m.Sessions); i++ {
			y := 4 + 2*(i-l.sideFirst)
			if y >= l.side.Max.Y {
				break
			}
			v := m.Sessions[i]
			icon := paint(c.Muted, "○")
			if v.PID != 0 {
				icon = paint(c.Success, "●")
			}
			if v.Status == "error" || v.Permission != "" {
				icon = bold(c.Warning, "!")
			} else if v.Busy {
				icon = paint(m.glow(float64(i)), "◉")
			}
			prefix := " "
			if m.sidebar && i == m.index {
				prefix = bold(c.Primary, "›")
			}
			row(scr, 0, y, w-1, prefix+icon+" "+clean(v.Title))
			if y+1 < l.side.Max.Y {
				row(scr, 3, y+1, w-4, paint(c.Muted, v.State()+" · "+clean(filepath.Base(v.CWD))))
			}
			if v.ID == s.ID || m.sidebar && i == m.index {
				tint(scr, image.Rect(0, y, w, min(y+2, l.side.Max.Y)), c.Selected, c.FG)
			}
		}
		tint(scr, l.side, c.Surface, c.FG)
	}
	r := l.chat
	title := bold(c.Primary, clean(s.Title)) + "  " + paint(c.Muted, clean(shortPath(s.CWD)+"  "+s.Model))
	status := paint(c.Success, s.State())
	if m.native() && s.PID > 0 {
		status = bold(c.Primary, "◆ PTY")
		if !m.direct() {
			status = bold(c.Accent, "Agentic")
		}
	}
	if s.Structured() && s.Tokens > 0 {
		title += "  " + paint(c.Primary, fmt.Sprintf("%d tok", s.Tokens))
	}
	if s.Structured() && s.Window > 0 {
		title += "  " + paint(c.Success, fmt.Sprintf("%d%% ctx", s.Used*100/s.Window))
	}
	if s.PID == 0 {
		status = paint(c.Warning, s.Status)
	}
	if s.Initializing {
		status = paint(c.Muted, "Connecting…")
	} else if s.Structured() && m.working() && m.level() > 0 {
		status = m.spinner.Render()
	}
	if m.Offset+m.scroll > 0 {
		status = paint(c.Accent, fmt.Sprintf("↑ %d · F4 live", m.Offset+m.scroll))
		if m.Unread {
			status = bold(c.Warning, "↓ New · F4 live")
		}
	}
	width := ansi.StringWidth(status)
	row(scr, r.Min.X, 1, r.Dx()-width-1, title)
	row(scr, r.Max.X-width, 1, width, status)
	if s.Structured() {
		m.drawChat(scr, r)
		if len(m.Messages) == 0 && !s.Initializing && s.PID > 0 {
			row(scr, r.Min.X, r.Min.Y+1, r.Dx(), paint(c.Muted, "Ready · send a prompt to start a turn"))
		}
	} else {
		draw(scr, r, strings.Join(m.Lines, "\n"))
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
	d, c, l := m.dialog, m.colors, m.layout
	r := l.modal
	// Suppress the portions of long terminal rows on either side of the
	// dialog. They can otherwise look like part of a permission question.
	band := image.Rect(l.side.Dx(), r.Min.Y, m.width, r.Max.Y)
	draw(scr, band, "")
	tint(scr, band, c.BG, c.FG)
	draw(scr, r, "")
	defer tint(scr, r, c.Surface, c.FG)
	x, y, w := r.Min.X+2, r.Min.Y+1, r.Dx()-4
	row(scr, x, y, w, bold(c.Primary, clean(d.title)))
	if d.review != "" {
		lines := strings.Split(ansi.Hardwrap(d.review, w, true), "\n")
		d.offset = min(d.offset, max(0, len(lines)-(r.Dy()-4)))
		draw(scr, image.Rect(x, y+1, x+w, r.Max.Y-2), strings.Join(lines[d.offset:], "\n"))
		row(scr, x, r.Max.Y-2, w, paint(c.Warning, "y approve   n decline   Esc back"))
		return nil
	}
	// Animate only the dialog margin, keeping the field and list stationary.
	for i := 0; i < r.Dy(); i++ {
		row(scr, r.Min.X, r.Min.Y+i, 1, paint(m.glow(float64(i)*.45), "▌"))
	}
	row(scr, x, y+1, w, d.field.View())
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
	if d.hint != "" {
		hint = d.hint
	}
	if d.problem != "" {
		row(scr, x, r.Max.Y-2, w, paint(c.Warning, clean(d.problem)))
	} else {
		row(scr, x, r.Max.Y-2, w, paint(c.Muted, hint))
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
	if m.menu != nil && pt.In(l.menu) {
		if selectRow(m.menu, l.menu, pt) {
			return m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
		}
		return
	}
	if pt.In(l.chat) && m.native() {
		m.sidebar = false
		return nil
	}
	if pt.In(l.side) && y >= 4 {
		i := l.sideFirst + (y-4)/2
		if i < len(m.Sessions) {
			m.selectSession(m.Sessions[i].ID)
		}
	} else if pt.In(l.home) {
		i := l.first + y - l.home.Min.Y
		if i < len(m.Sessions)+len(m.agents) {
			m.home = i
			if m.editor.Value() == "" {
				return m.key(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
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
