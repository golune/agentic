package tui

import (
	"image"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/golune/agentic/internal/clipboard"
	"github.com/rivo/uniseg"
)

type anchor struct {
	id              uint64
	lo, hi          int
	source, visible string
}
type selectionState struct {
	start, end   anchor
	drag, valid  bool
	press, point image.Point
	last         time.Time
	clicks       int
	generation   uint64
	edge         bool
	moved        bool
	pinned       bool
}
type edgeScroll uint64
type copied struct {
	generation uint64
	backend    string
	err        error
}

func (m *Model) clearSelection() {
	if m.sel.pinned {
		m.chat.dirty = true
	}
	m.sel = selectionState{generation: m.sel.generation + 1}
}
func (m *Model) chatArea() image.Rectangle {
	r := m.layout.chat
	if s := m.current(); s != nil && s.Shared && r.Dy() >= 10 {
		r.Min.Y++
	}
	return r
}
func (m *Model) topRow() int { return max(0, len(m.chat.rows)-m.scroll-m.chatArea().Dy()) }

// Convert a grapheme to a span of terminal cells. Wide glyphs, joined emoji
// and combining marks are indivisible even when hit on the trailing cell.
func (m *Model) cells(row sourceRow, visit func(lo, hi, x, w int) bool) {
	text := m.chat.blocks[row.block].text[row.lo:row.hi]
	g := uniseg.NewGraphemes(text)
	x := row.pad
	for g.Next() {
		l, h := g.Positions()
		width := g.Width()
		if g.Str() == "\t" {
			width = min(4, max(1, m.chat.width-row.pad))
		}
		if !visit(row.lo+l, row.lo+h, x, width) {
			return
		}
		x += width
	}
}
func (m *Model) hit(pt image.Point, dir int) anchor {
	r := m.chatArea()
	top := m.topRow()
	i := top + min(max(pt.Y-r.Min.Y, 0), max(0, r.Dy()-1))
	x := pt.X - r.Min.X
	if dir != 0 && i >= len(m.chat.rows) {
		i = len(m.chat.rows) - 1
		x = r.Dx()
	}
	for i >= 0 && i < len(m.chat.rows) {
		row := m.chat.rows[i]
		if !row.header {
			b := m.chat.blocks[row.block]
			a := anchor{id: b.id, lo: row.hi, hi: row.hi, source: m.chat.messages[row.block].Text, visible: b.text}
			if x < row.pad {
				a.lo, a.hi = row.lo, row.lo
				return a
			}
			m.cells(row, func(lo, hi, col, w int) bool {
				if x < col+w {
					a.lo, a.hi = lo, hi
					return false
				}
				return true
			})
			return a
		}
		if dir == 0 {
			return anchor{}
		}
		i += dir
		if dir > 0 {
			x = 0
		} else {
			x = r.Dx()
		}
	}
	return anchor{}
}
func (m *Model) bounds() (int, int, int, int, bool) {
	a, b := m.sel.start, m.sel.end
	i, j := -1, -1
	for n, block := range m.chat.blocks {
		if block.id == a.id {
			i = n
		}
		if block.id == b.id {
			j = n
		}
	}
	if !m.sel.valid || i < 0 || j < 0 {
		return 0, 0, 0, 0, false
	}
	if i > j || i == j && a.lo > b.lo {
		a, b = b, a
		i, j = j, i
	}
	return i, min(a.lo, len(m.chat.blocks[i].text)), j, min(b.hi, len(m.chat.blocks[j].text)), true
}
func (m *Model) selectedText() string {
	i, lo, j, hi, ok := m.bounds()
	if !ok {
		return ""
	}
	var text strings.Builder
	for k := i; k <= j; k++ {
		s := m.chat.blocks[k].text
		if s == "" {
			continue
		}
		if k == j {
			s = s[:hi]
		}
		if k == i {
			s = s[min(lo, len(s)):]
		}
		if text.Len() > 0 {
			text.WriteByte('\n')
		}
		text.WriteString(s)
	}
	return text.String()
}
func (m *Model) highlight(scr uv.Screen, r image.Rectangle, first, last int) {
	if !m.sel.valid {
		return
	}
	i, lo, j, hi, ok := m.bounds()
	if !ok {
		return
	}
	cfg := m.cfg.Config().Selection
	bg := accent(strings.TrimPrefix(cfg.Background, "#"), m.colors.Primary)
	fg := accent(strings.TrimPrefix(cfg.Foreground, "#"), m.colors.BG)
	for n := first; n < last; n++ {
		row := m.chat.rows[n]
		if row.header || row.block < i || row.block > j {
			continue
		}
		m.cells(row, func(l, h, x, w int) bool {
			if row.block == i && h <= lo || row.block == j && l >= hi {
				return true
			}
			for offset := 0; offset < w; offset++ {
				if r.Min.X+x+offset >= r.Max.X {
					break
				}
				cell := scr.CellAt(r.Min.X+x+offset, r.Min.Y+n-first)
				if cell != nil && cell.Width > 0 {
					cell.Style.Bg = bg
					cell.Style.Fg = fg
				}
			}
			return true
		})
	}
}

func (m *Model) beginSelection(pt image.Point) bool {
	if m.git != nil {
		return false
	}
	s := m.current()
	if !m.cfg.Config().Selection.Enabled || s == nil || !s.Structured() || m.dialog != nil || m.menu != nil || !pt.In(m.chatArea()) {
		m.clearSelection()
		return false
	}
	prev := m.sel
	m.clearSelection()
	a := m.hit(pt, 0)
	q := &m.sel
	q.start, q.end, q.press, q.point, q.drag, q.last, q.clicks = a, a, pt, pt, true, time.Now(), 1
	if pt == prev.press && a.id == prev.start.id && time.Since(prev.last) < 400*time.Millisecond {
		q.clicks = prev.clicks%3 + 1
	}
	if q.clicks > 1 && a.id != 0 {
		for _, b := range m.chat.blocks {
			if b.id != a.id {
				continue
			}
			lo, hi := a.lo, a.hi
			if q.clicks == 3 {
				lo = strings.LastIndex(b.text[:lo], "\n") + 1
				if idx := strings.IndexByte(b.text[hi:], '\n'); idx >= 0 {
					hi += idx
				} else {
					hi = len(b.text)
				}
			} else {
				word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_' }
				if r, _ := utf8.DecodeRuneInString(b.text[lo:hi]); word(r) {
					for lo > 0 {
						r, w := utf8.DecodeLastRuneInString(b.text[:lo])
						if !word(r) {
							break
						}
						lo -= w
					}
					for hi < len(b.text) {
						r, w := utf8.DecodeRuneInString(b.text[hi:])
						if !word(r) {
							break
						}
						hi += w
					}
				}
			}
			q.start.lo, q.end.hi, q.valid = lo, hi, lo < hi
			break
		}
	}
	return true
}
func (m *Model) dragTo(pt image.Point) tea.Cmd {
	q := &m.sel
	if !q.drag {
		return nil
	}
	if pt == q.point && !q.edge {
		return nil
	}
	q.point = pt
	q.moved = true
	r := m.chatArea()
	d := 0
	if pt.Y < r.Min.Y {
		d = 1
	} else if pt.Y >= r.Max.Y {
		d = -1
	}
	var tick tea.Cmd
	if d != 0 && m.cfg.Config().Selection.AutoScroll && !q.edge {
		old := m.scroll
		m.scrollBy(d)
		if old != m.scroll {
			q.edge = true
			gen := q.generation
			tick = tea.Tick(65*time.Millisecond, func(time.Time) tea.Msg { return edgeScroll(gen) })
		}
	}
	dir := -1
	if pt.Y < q.press.Y || pt.Y == q.press.Y && pt.X < q.press.X {
		dir = 1
	}
	if q.start.id == 0 {
		q.start = m.hit(q.press, -dir)
	}
	if a := m.hit(pt, dir); a.id != 0 {
		q.end = a
		q.valid = q.start.id != 0
	}
	return tick
}
func (m *Model) endSelection(pt image.Point) tea.Cmd {
	if !m.sel.drag {
		return nil
	}
	if pt != m.sel.point {
		m.dragTo(pt)
	}
	q := &m.sel
	q.drag, q.edge = false, false
	if !q.valid {
		n := m.topRow() + pt.Y - m.chatArea().Min.Y
		if !q.moved && pt == q.press && n >= 0 && n < len(m.chat.rows) {
			row := m.chat.rows[n]
			if row.header && m.chat.blocks[row.block].toggle && m.chat.lines[n] != "" {
				if key := m.chat.blocks[row.block].toolKey; key != "" {
					m.toolExpanded[key] = !m.toolOpen(key)
				} else {
					m.expanded[m.Active] = !m.expanded[m.Active]
				}
				m.chat = chatCache{}
			}
		}
		return nil
	}
	if m.cfg.Config().Selection.AutoCopy {
		return m.copySelection()
	}
	return nil
}
func (m *Model) copySelection() tea.Cmd {
	text := m.selectedText()
	if text == "" || m.sel.drag {
		return nil
	}
	return m.copyText(text)
}
func (m *Model) copyText(text string) tea.Cmd {
	gen, backend := m.sel.generation, m.cfg.Config().Selection.Backend
	return func() tea.Msg {
		b := clipboard.Backend(backend)
		if b == "osc52" {
			return tea.Sequence(tea.SetClipboard(text), func() tea.Msg { return copied{gen, b, nil} })()
		}
		return copied{gen, b, clipboard.Write(b, text)}
	}
}
