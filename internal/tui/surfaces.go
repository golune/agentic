package tui

import (
	"image"
	"image/color"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/adapters"
	"github.com/golune/agentic/internal/session"
)

// Navigation uses the same geometry for drawing, left click and context menus.
// Reserve a row between the two groups, except when scrolling within a group.
func (m *Model) sideY(i int) int {
	first := m.layout.sideFirst
	y := 5 + 2*(i-first)
	if first < len(m.Sessions) && i >= len(m.Sessions) {
		y++
	}
	return y
}
func (m *Model) sideHit(y int) (session.Session, bool) {
	for i, v := range m.navigation() {
		if i < m.layout.sideFirst {
			continue
		}
		top := m.sideY(i)
		if y < top {
			break
		}
		if y < top+2 {
			return v, true
		}
	}
	return session.Session{}, false
}

func (m *Model) metadata(scr uv.Screen, s *session.Session, r image.Rectangle) {
	if r.Dx() < 28 || m.height < 13 {
		return
	}
	c := m.colors
	label := s.Model
	if label == "" {
		label = s.AgentName
	}
	if label == "" {
		label = "Agent default"
	}
	suffix := string(adapters.For(s.AgentID).Protocol)
	if s.Shared {
		label = "Room · " + session.Short(s.Title)
		suffix = s.Policy.Mode
	}
	if !s.Shared && s.Structured() {
		suffix += "  ·  " + accessLabel(*s)
	}
	if s.Desk.Chat && r.Dx() >= 50 && m.height >= 15 {
		row(scr, r.Min.X+2, r.Min.Y, r.Dx()-13, paint(c.Muted, "+ Context   Access      Coordinate"))
		row(scr, r.Max.X-9, r.Min.Y, 8, bold(m.accentOf(*s), m.icon("send")+" Send"))
	}
	text := bold(c.Primary, clean(label)) + paint(c.Muted, "  ·  "+clean(suffix))
	if s.CWD != "" {
		text += paint(c.Muted, "  ·  ") + paint(c.FG, clean(shortPath(s.CWD)))
	}
	if !s.Shared && r.Dx() >= 65 {
		text += paint(c.Muted, "  ·  "+clean(session.Short(s.Title)))
	}
	row(scr, r.Min.X+2, r.Max.Y-1, r.Dx()-3, text)
}

// Recolor the viewport after VT emulation. The original bytes, cell widths,
// input modes, cursor and scrollback remain owned by the terminal.
func (m *Model) terminalSurface(scr uv.Screen, r image.Rectangle) {
	c := m.colors
	colors := [8]color.Color{c.Muted, c.Error, c.Success, c.Warning, c.Info, c.Accent, c.Primary, c.FG}
	// Cache only within this frame, bounding the lifetime of arbitrary RGB data.
	mapped := map[color.Color]color.Color{}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			cell := scr.CellAt(x, y)
			if cell == nil || cell.Width == 0 {
				continue
			}
			st := &cell.Style
			if st.Bg != nil {
				red, g, b, _ := st.Bg.RGBA()
				if max(red, g, b)-min(red, g, b) < 0x1800 {
					if max(red, g, b) < 0x1800 {
						st.Bg = c.BG
					} else {
						st.Bg = c.Selected
					}
				} else {
					st.Bg = blend(c.BG, st.Bg, .32)
				}
			}
			if st.Fg == nil {
				continue
			}
			if fg, ok := mapped[st.Fg]; ok {
				st.Fg = fg
				continue
			}
			fg := st.Fg
			switch v := fg.(type) {
			case ansi.BasicColor:
				fg = colors[v%8]
			case ansi.IndexedColor:
				if v < 16 {
					fg = colors[v%8]
				} else {
					fg = m.terminalInk(fg)
				}
			default:
				fg = m.terminalInk(fg)
			}
			mapped[st.Fg] = fg
			st.Fg = fg
		}
	}
}
func (m *Model) terminalInk(src color.Color) color.Color {
	c := m.colors
	r, g, b, _ := src.RGBA()
	switch {
	case max(r, g, b)-min(r, g, b) < 0x1800:
		if max(r, g, b) < 0x9000 {
			return c.Muted
		}
		return c.FG
	case r > g+0x2400 && r > b+0x2400:
		return c.Error
	case g > r+0x2000 && g > b+0x1200:
		return c.Success
	case r > b+0x2800 && g > b+0x2800:
		return c.Warning
	case b > r+0x1800:
		return c.Info
	default:
		return c.Accent
	}
}

func (m *Model) eventSurface(scr uv.Screen, r image.Rectangle, msg session.Message, header bool) {
	c := m.colors
	bg, fg := c.Surface, c.FG
	switch msg.Role {
	case "You":
		bg = c.Selected
	case "Command":
		if !header {
			fg = c.Primary
		}
	case "Result":
		fg = c.Success
	case "Output":
	case "Tool":
		if toolFailed(msg) {
			fg = c.Error
		}
	case "Error":
		fg = c.Error
	default:
		return
	}
	if header && msg.Role != "You" {
		bg = m.raised()
	}
	tint(scr, r, bg, fg)
}

// A small inset keeps event text clear of the edge of each surface. Copy
// coordinates continue to reference the original unpadded strings.
func (b *chatBlock) inset(n int) {
	if n == 0 {
		return
	}
	for i := range b.lines {
		if b.lines[i] != "" {
			b.lines[i] = strings.Repeat(" ", n) + b.lines[i]
			b.rows[i].pad += n
		}
	}
}
