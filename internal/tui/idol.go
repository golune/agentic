package tui

import (
	"image"
	"math"

	uv "github.com/charmbracelet/ultraviolet"
)

func (m *Model) drawArt(scr uv.Screen, r image.Rectangle, t float64, intro bool) {
	if m.cfg.Config().HideArt {
		return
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
}
