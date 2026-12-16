package supervisor

import (
	"strings"
	"unicode/utf8"

	"charm.land/cvt"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/session"
)

// CVT owns parsing and the live grid. Drain its primary rows into a compact
// rendered ring after each read. Count pushes even when the ring is full.
type terminal struct {
	vt          *cvt.Emulator
	modes       map[ansi.Mode]bool
	rows        []string
	head, limit int
}
type position struct {
	offset int
	unread bool
}

func (c *client) position(id string) *position {
	if c.views == nil {
		c.views = map[string]*position{}
	}
	if c.views[id] == nil {
		c.views[id] = &position{}
	}
	return c.views[id]
}
func newTerminal(w, h, limit int) terminal {
	t := terminal{vt: cvt.NewEmulator(w, h), limit: limit, modes: map[ansi.Mode]bool{}}
	modes := t.modes
	t.vt.SetCallbacks(cvt.Callbacks{
		EnableMode:  func(mode ansi.Mode) { modes[mode] = true },
		DisableMode: func(mode ansi.Mode) { delete(modes, mode) },
	})
	t.vt.SetScrollbackSize(min(limit, 16384))
	return t
}
func (t *terminal) transcript(limit int) string {
	if t.vt == nil {
		return ""
	}
	lines := make([]string, 0, len(t.rows)+t.vt.Height())
	for i := range len(t.rows) {
		lines = append(lines, t.rows[(t.head+i)%len(t.rows)])
	}
	for y := range t.vt.Height() {
		lines = append(lines, t.line(y).Render())
	}
	text := ansi.Strip(strings.Join(lines, "\n"))
	if len(text) > limit {
		text = text[len(text)-limit:]
		for len(text) > 0 && !utf8.RuneStart(text[0]) {
			text = text[1:]
		}
	}
	return text
}
func (t *terminal) mouse() bool {
	return t.modes[ansi.ModeMouseX10] || t.modes[ansi.ModeMouseNormal] || t.modes[ansi.ModeMouseHighlight] || t.modes[ansi.ModeMouseButtonEvent] || t.modes[ansi.ModeMouseAnyEvent]
}
func (s *hub) writeTerminal(p *process, b []byte) {
	if _, err := p.vt.Write(b); err != nil {
		p.Detail = err.Error()
		return
	}
	s.collect(p, true)
}
func (s *hub) collect(p *process, output bool) {
	n := p.vt.ScrollbackLen()
	sb := p.vt.Scrollback()
	for i := range n {
		line := sb.Line(i).Render()
		if len(p.rows) < p.limit {
			p.rows = append(p.rows, line)
		} else {
			p.rows[p.head] = line
			p.head = (p.head + 1) % p.limit
		}
	}
	p.vt.ClearScrollback()
	for c := range s.clients {
		if pos := c.views[p.ID]; pos != nil && pos.offset > 0 {
			pos.offset = min(len(p.rows), pos.offset+n)
			pos.unread = pos.unread || output
		}
	}
}
func (t *terminal) frame(f *session.Snapshot, pos *position) {
	vt := t.vt
	back := len(t.rows)
	f.AllMotion = t.modes[ansi.ModeMouseAnyEvent]
	f.Alternate, f.MouseReporting = vt.IsAltScreen(), t.mouse()
	pos.offset = min(max(0, pos.offset), back)
	f.Offset, f.Unread = pos.offset, pos.unread
	for y := -pos.offset; y < vt.Height()-pos.offset; y++ {
		switch {
		case y < 0:
			f.Lines = append(f.Lines, t.rows[(t.head+back+y)%back])
		case f.Alternate && pos.offset > 0:
			// History override must not splice the alternate application into main history.
			f.Lines = append(f.Lines, "")
		default:
			f.Lines = append(f.Lines, t.line(y).Render())
		}
	}
	pt := vt.CursorPosition()
	f.CursorX, f.CursorY, f.CursorVisible = pt.X, pt.Y, !vt.CursorHidden() && pos.offset == 0
}
func (p *process) scroll(c *client, delta int) {
	pos := c.position(p.ID)
	if len(p.rows) == 0 && delta > 0 {
		c.notice = "No primary history · F4 live"
		return
	}
	pos.offset = min(len(p.rows), max(0, pos.offset+delta))
	if pos.offset == 0 {
		pos.unread = false
	}
}

// CVT resizes the grid from its top left, discarding the bottom rows. Move
// the primary rows above the new cursor viewport into history first. Never
// inject escape sequences into an application or into a partial parser state.
func (s *hub) resizeTerminal(p *process, w, h int) {
	vt := p.vt
	if shift := vt.CursorPosition().Y - h + 1; shift > 0 && !vt.IsAltScreen() {
		for y := range shift {
			vt.Scrollback().Push(p.line(y))
		}
		s.collect(p, false)
		for y := range h {
			line := p.line(y + shift)
			for x := range line {
				if line[x].Width > 0 {
					vt.SetCell(x, y, &line[x])
				}
			}
		}
	}
	vt.Resize(w, h)
}
func (t *terminal) line(y int) uv.Line {
	row := make(uv.Line, t.vt.Width())
	for x := range row {
		if cell := t.vt.CellAt(x, y); cell != nil {
			row[x] = *cell
		}
	}
	return row
}
