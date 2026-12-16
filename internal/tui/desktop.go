package tui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
)

// Each control has a terminal-safe fallback. Only opt-in fonts use private glyphs.
var symbols = map[string][3]string{
	"home": {"#", "⌂", ""}, "chat": {">", "◌", ""}, "library": {"=", "≡", ""},
	"inbox": {"!", "◇", ""}, "stats": {"%", "▥", ""}, "ideas": {"+", "✧", ""},
	"settings": {"*", "⚙", ""}, "search": {"/", "⌕", ""}, "pin": {"*", "★", ""},
	"folder": {"/", "›", ""}, "send": {">", "↑", ""}, "access": {"!", "◈", ""},
}

func (m *Model) icon(key string) string {
	v := symbols[key]
	if asciiBrand() {
		return v[0]
	}
	if m.cfg.Config().NerdFont {
		return v[2]
	}
	return v[1]
}

type surfaces struct{ panel, hover, shadow color.Color }

func (m *Model) surfaces() surfaces {
	c := m.colors
	return surfaces{blend(c.Surface, c.Selected, .23), blend(c.Surface, c.Selected, .8), blend(c.BG, color.Black, .46)}
}

var inks = map[string]color.Color{
	"Blue": color.RGBA{96, 174, 255, 255}, "Orange": color.RGBA{255, 169, 67, 255},
	"Teal": color.RGBA{88, 215, 223, 255}, "Green": color.RGBA{96, 215, 128, 255},
	"Purple": color.RGBA{200, 143, 255, 255}, "Yellow": color.RGBA{250, 212, 83, 255}, "Pink": color.RGBA{255, 110, 157, 255},
}

func (m *Model) accentOf(s session.Session) color.Color {
	a := inks[s.Desk.Accent]
	if a == nil {
		n := 0
		for _, ch := range s.ID {
			n = (31*n + int(ch)) % len(session.Accents)
		}
		a = inks[session.Accents[n]]
	}
	if m.light {
		return blend(a, color.Black, .43)
	}
	return a
}

// Corners occupy only the outer padding. A shadow shades one neighboring
// row and column without shifting text, cursor positions or click geometry.
func (m *Model) panel(scr uv.Screen, r image.Rectangle, fill, base color.Color, shadow bool) {
	r = r.Intersect(scr.Bounds())
	if r.Empty() {
		return
	}
	tint(scr, r, fill, m.colors.FG)
	if r.Dx() < 4 || r.Dy() < 2 {
		return
	}
	if !asciiBrand() {
		for i, g := range []string{"╭", "╮", "╰", "╯"} {
			x, y := r.Min.X, r.Min.Y
			if i%2 != 0 {
				x = r.Max.X - 1
			}
			if i >= 2 {
				y = r.Max.Y - 1
			}
			scr.SetCell(x, y, &uv.Cell{Content: g, Width: 1, Style: uv.Style{Fg: fill, Bg: base}})
		}
	}
	if !shadow {
		return
	}
	shade := m.surfaces().shadow
	for y := r.Min.Y + 1; y <= r.Max.Y; y++ {
		start := r.Max.X
		if y == r.Max.Y {
			start = r.Min.X + 1
		}
		for x := start; x <= r.Max.X; x++ {
			if image.Pt(x, y).In(scr.Bounds()) {
				if cell := scr.CellAt(x, y); cell != nil {
					cell.Style.Bg = shade
				}
			}
		}
	}
}
func (m *Model) transition(from, to color.Color) color.Color {
	if !m.reacting() {
		return to
	}
	t := max(0., min(1., (m.motion.t-m.motion.effects.last.at)/transitionSeconds))
	return blend(from, to, theme.Ease(t))
}

var shortcuts = []choice{{"chat", "AgenticChat"}, {"library", "Library"}, {"inbox", "Inbox"}, {"stats", "Activity"}, {"ideas", "Ideas"}}

func (m *Model) homeRail() int {
	if m.Active == "" && m.width >= 86 && m.height >= 19 {
		// Keep 44 cells for cards and 16 for artwork at the breakpoint.
		return min(28, m.width/4, m.width-68)
	}
	return 0
}

// Give artwork its own column only when the full launcher fits beside it.
// Compact dashboards reserve space above the tabs so rows keep their width.
func (m *Model) layoutOverview(l *layout) {
	r := l.home
	l.overview = image.Rect(r.Min.X, 2, r.Max.X, r.Min.Y-1)
	if m.cfg.Config().HideArt || m.width < 72 || m.height < 17 || m.character == nil && m.artwork == nil {
		return
	}
	const gap = 2
	if r.Dx() >= 84 {
		width := min(64, r.Dx()-56, r.Dx()*2/5)
		l.artwork = image.Rect(r.Max.X-width, 2, r.Max.X, r.Max.Y)
		l.home.Max.X = l.artwork.Min.X - gap
	} else {
		width := min((l.overview.Dy()*8+2)/3, r.Dx()-44-gap)
		if width < 16 || l.overview.Dy() < 6 {
			return
		}
		l.artwork = image.Rect(r.Max.X-width, 2, r.Max.X, l.overview.Max.Y)
	}
	l.overview.Max.X = l.artwork.Min.X - gap
}

func (l layout) overviewCard(i int) image.Rectangle {
	r := l.overview
	if r.Dx() < 44 || r.Dy() < 6 {
		return image.Rectangle{}
	}
	return image.Rect(r.Min.X+i*r.Dx()/3, 4, r.Min.X+(i+1)*r.Dx()/3-1, 6)
}

func (m *Model) drawOverview(scr uv.Screen) {
	r, c := m.layout.overview, m.colors
	if m.height < 17 {
		return
	}
	rail := m.homeRail()
	if rail > 0 {
		row(scr, 2, 2, rail-3, bold(c.Muted, "Navigate"))
		for i, v := range shortcuts {
			y := 4 + i
			label := v.label
			if v.value == "inbox" && len(m.Inbox) > 0 {
				label += fmt.Sprintf("  %d", len(m.Inbox))
			}
			row(scr, 2, y, rail-3, paint(c.Primary, m.icon(v.value))+"  "+paint(c.FG, label))
		}
		row(scr, 2, 11, rail-3, bold(c.Muted, "Pinned & recent"))
		for i, s := range m.recent {
			y := 13 + 2*i
			if y >= m.height-5 {
				break
			}
			icon := "●"
			if s.Desk.Pinned {
				icon = m.icon("pin")
			}
			row(scr, 2, y, rail-3, paint(m.transition(c.Muted, m.accentOf(s)), icon)+"  "+clean(session.Short(s.Title)))
			row(scr, 5, y+1, rail-6, paint(c.Muted, s.State()))
		}
		if len(m.recent) == 0 && m.height > 19 {
			row(scr, 2, 13, rail-3, paint(c.Muted, "No recent work"))
		}
		tint(scr, image.Rect(0, 1, rail, m.height-1), c.Surface, c.FG)
	}
	x, w := r.Min.X, r.Dx()
	row(scr, x, 2, w, bold(c.FG, "Overview")+"   "+paint(c.Muted, clean(shortPath(m.cwd))))
	if m.layout.overviewCard(0).Empty() {
		row(scr, x, 4, w, paint(c.Primary, "/chat  /library  /inbox"))
		return
	}
	info := m.totals
	for i, item := range []struct {
		title, value string
		fg           color.Color
	}{
		{"Working", fmt.Sprintf("%d active", info.busy), c.Primary},
		{"Review", fmt.Sprintf("%d pending", len(m.Inbox)), c.Warning},
		{"Completed", fmt.Sprintf("%d turns", info.done), c.Success},
	} {
		card := m.layout.overviewCard(i)
		row(scr, card.Min.X+2, card.Min.Y, card.Dx()-3, paint(c.Muted, item.title))
		row(scr, card.Min.X+2, card.Min.Y+1, card.Dx()-3, bold(item.fg, item.value))
		m.panel(scr, card, m.surfaces().panel, c.BG, false)
	}
	if r.Dy() >= 8 {
		line := "Choose an agent or open AgenticChat to plan your next task"
		if w < ansi.StringWidth(line) {
			line = "Choose an agent or open AgenticChat"
		}
		if len(m.Inbox) > 0 {
			line = "Review  ·  " + m.Inbox[0].Member + "  /  " + m.Inbox[0].Kind
		} else if len(m.recent) > 0 {
			prefix, suffix := "Continue  ·  ", "  /  "+m.recent[0].State()
			title := clean(session.Short(m.recent[0].Title))
			line = prefix + ansi.Truncate(title, max(1, w-ansi.StringWidth(prefix+suffix)), "…") + suffix
		}
		row(scr, x, 7, w, paint(c.Muted, clean(line)))
	}
}
func (m *Model) toolbar(scr uv.Screen, right string) {
	c := m.colors
	left := m.styled(theme.ComponentBrand, c.FG, true, m.icon("home")+"  Workspace")
	if m.width >= 62 {
		left += "    " + paint(c.Primary, m.icon("chat")+" AgenticChat") + "    " + paint(c.Muted, m.icon("library")+" Library")
	}
	if len(m.Inbox) > 0 {
		right = m.icon("inbox") + fmt.Sprintf(" %d pending · %s", len(m.Inbox), m.cfg.Config().InboxKey)
	} else if m.width >= 94 && m.Active != "" {
		right += "    " + m.icon("inbox") + " Inbox"
	}
	rw := ansi.StringWidth(right)
	if m.width >= rw+17 || len(m.Inbox) > 0 {
		x := max(1, m.width-rw-2)
		fg := c.Muted
		if len(m.Inbox) > 0 {
			fg = m.transition(c.FG, c.Warning)
		}
		row(scr, x, 0, m.width-x, bold(fg, right))
		row(scr, 2, 0, x-4, left)
	} else {
		row(scr, 1, 0, m.width-2, left)
	}
	tint(scr, image.Rect(0, 0, m.width, 1), m.compBG(theme.ComponentHeader, m.transition(c.Surface, m.surfaces().panel)), c.FG)
}
func (m *Model) controlsAt(x, y int) string {
	if y == 0 {
		if len(m.Inbox) > 0 && x >= max(1, m.width-ansi.StringWidth(m.cfg.Config().InboxKey)-17) {
			return "inbox"
		}
		if x < 15 {
			return "dashboard"
		}
		if m.width >= 62 && x >= 18 && x < 32 {
			return "chat"
		}
		if m.width >= 62 && x >= 35 && x < 45 {
			return "library"
		}
		if m.Active != "" && m.width >= 94 && x >= m.width-10 {
			return "inbox"
		}
	}
	if rail := m.homeRail(); rail > 0 && x < rail && y >= 4 && y < 4+len(shortcuts) {
		return shortcuts[y-4].value
	}
	for i, op := range []string{"library", "inbox", "stats"} {
		if image.Pt(x, y).In(m.layout.overviewCard(i)) {
			return op
		}
	}
	return ""
}
func progress(n, total int64, width int) string {
	k := int(min(int64(width), max(int64(0), n)*int64(width)/max(int64(1), total)))
	return strings.Repeat("━", k) + strings.Repeat("─", width-k)
}
