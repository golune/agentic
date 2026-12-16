package tui

import (
	"image"
	"math"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/theme"
)

func (m *Model) drawArt(scr uv.Screen, r image.Rectangle, t float64, intro bool) {
	if m.cfg.Config().HideArt || r.Empty() {
		return
	}
	if m.artwork != nil {
		switch m.artwork.Kind {
		case "frames":
			m.drawFramesArt(scr, r, t, intro)
			return
		case "fetch":
			m.drawFetchArt(scr, r, t, intro)
			return
		}
	}
	h := min(24, r.Dy(), r.Dx()*3/8)
	if h < 6 {
		return
	}
	w := h * 8 / 3
	left, top := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
	if m.character == nil {
		// Non-character themes use a centered spectrum in the same art slot.
		for x := 1; x < w; x += 2 {
			phase := float64(x-w/2) * .28
			amplitude := math.Exp(-phase*phase/26) * (.6 + .4*math.Cos(phase+t*4))
			span := int(float64(h-1) * amplitude / 2)
			for y := -span; y <= span; y++ {
				scr.SetCell(left+x, top+h/2+y, &uv.Cell{Content: "█", Width: 1, Style: uv.Style{Fg: m.glow(phase)}})
			}
		}
		m.scanlines(scr, r)
		return
	}
	if m.artwork != nil {
		return
	}
	pixels := m.character.PixelsAtSize(t, intro, w, 2*h)
	inks := m.character.Inks
	for y := range h {
		for x := range w {
			a, b := pixels[2*y][x], pixels[2*y+1][x]
			if a == 0 && b == 0 {
				continue
			}
			glyph := "▀"
			if a == 0 {
				a, b = b, a
				glyph = "▄"
			}
			scr.SetCell(left+x, top+y, &uv.Cell{Content: glyph, Width: 1, Style: uv.Style{Fg: inks[a], Bg: inks[b]}})
		}
	}
	m.scanlines(scr, r)
}

func (m *Model) drawFramesArt(scr uv.Screen, r image.Rectangle, t float64, _ bool) {
	art := m.artwork
	if art == nil || len(art.Frames) == 0 || r.Empty() {
		return
	}
	fps := art.FPS
	if fps <= 0 {
		fps = 8
	}
	idx := int(math.Floor(t*fps)) % len(art.Frames)
	if idx < 0 {
		idx += len(art.Frames)
	}
	lines := strings.Split(art.Frames[idx], "\n")
	if len(lines) > r.Dy() {
		lines = lines[:r.Dy()]
	}
	width := 0
	for _, line := range lines {
		width = max(width, ansi.StringWidth(line))
	}
	if width == 0 {
		return
	}
	top := r.Min.Y + max(0, (r.Dy()-len(lines))/2)
	left := r.Min.X + max(0, (r.Dx()-width)/2)
	phase := 0.0
	if art.ColorCycle {
		phase = math.Mod(t*.12, 1)
	}
	for i, line := range lines {
		if width > r.Dx() {
			line = ansi.Truncate(line, r.Dx(), "")
		}
		text := m.gradientText(line, art.Colors, phase, art.ColorCycle)
		row(scr, left, top+i, min(width, r.Dx()), text)
	}
	m.scanlines(scr, r)
}

// fetchArtSlot matches the character artwork slot: it scales with the
// terminal, caps at 24 rows, and centers an 8:3 cell rectangle in the art area.
func fetchArtSlot(r image.Rectangle) (image.Rectangle, bool) {
	h := min(24, r.Dy(), r.Dx()*3/8)
	if h < 6 {
		return image.Rectangle{}, false
	}
	w := h * 8 / 3
	left, top := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
	return image.Rect(left, top, left+w, top+h), true
}

func (m *Model) drawFetchArt(scr uv.Screen, r image.Rectangle, t float64, _ bool) {
	if m.artwork == nil {
		return
	}
	slot, ok := fetchArtSlot(r)
	if !ok {
		return
	}
	if m.systemThemeActive() {
		// Keep the distro recognizable throughout its motion cycle, even on a
		// short screen. Reserve a fixed caption outside the animated relief.
		if slot.Dy() >= 9 {
			name := strings.TrimPrefix(theme.Lookup(theme.System).Label, "System · ")
			row(scr, slot.Min.X+max(0, (slot.Dx()-ansi.StringWidth(name))/2), slot.Max.Y-1, slot.Dx(), bold(m.colors.Primary, name))
			slot.Max.Y -= 2
		}
		t = .48 * math.Sin(t*1.45)
	}
	cells := m.artwork.RenderFetch(t, slot.Dx(), slot.Dy())
	for y, line := range cells {
		for x, cell := range line {
			if cell.Glyph == "" || cell.Glyph == " " {
				continue
			}
			scr.SetCell(slot.Min.X+x, slot.Min.Y+y, &uv.Cell{Content: cell.Glyph, Width: 1, Style: uv.Style{Fg: cell.Color}})
		}
	}
	m.scanlines(scr, r)
}

func (m *Model) scanlines(scr uv.Screen, r image.Rectangle) {
	if !m.effects.Scanlines || r.Empty() || m.level() == 0 {
		return
	}
	r = r.Intersect(scr.Bounds())
	bg := blend(m.colors.BG, m.colors.Primary, .07)
	for y := r.Min.Y; y < r.Max.Y; y += 2 {
		for x := r.Min.X; x < r.Max.X; x++ {
			cell := scr.CellAt(x, y)
			if cell != nil && cell.Width > 0 && cell.Style.Bg == nil {
				cell.Style.Bg = bg
			}
		}
	}
}
