package theme

import (
	"image/color"
	"math"
	"strings"
)

func ricerComponents() [ComponentCount]Style {
	var c [ComponentCount]Style
	set := func(comp Component, fg, bg color.Color, bold, italic, underline bool) {
		c[comp] = Style{Fg: fg, Bg: bg, Bold: bold, Italic: italic, Underline: underline, Set: true}
	}
	set(ComponentHeader, rgb(0x35f2ff), nil, true, false, false)
	set(ComponentStatus, rgb(0xffd166), nil, false, false, false)
	set(ComponentFooter, rgb(0x8292b8), nil, false, false, false)
	set(ComponentTabs, rgb(0xff4fd8), nil, true, false, false)
	set(ComponentList, rgb(0xf2f7ff), nil, false, false, false)
	set(ComponentSelected, rgb(0x050711), rgb(0x35f2ff), true, false, false)
	set(ComponentEditor, rgb(0xf2f7ff), rgb(0x0b1022), false, false, false)
	set(ComponentComposer, rgb(0xf2f7ff), rgb(0x0b1022), false, false, false)
	set(ComponentMenu, rgb(0xf2f7ff), rgb(0x0b1022), false, false, false)
	set(ComponentDialog, rgb(0xf2f7ff), rgb(0x0b1022), false, false, false)
	set(ComponentBorder, rgb(0x35f2ff), nil, false, false, false)
	set(ComponentUser, rgb(0xff4fd8), nil, true, false, false)
	set(ComponentAssistant, rgb(0x35f2ff), nil, true, false, false)
	set(ComponentTool, rgb(0x5dffa8), nil, true, false, false)
	set(ComponentDecision, rgb(0xff4fd8), nil, true, false, false)
	set(ComponentAccent, rgb(0xff4fd8), nil, false, false, false)
	set(ComponentMuted, rgb(0x8292b8), nil, false, false, false)
	return c
}

// ricerFrames builds a small synthwave showcase: a scanline sun over a moving
// perspective grid, plus twinkling stars. It is intentionally procedural so
// the default ricer theme stays compact while showing continuous motion.
func ricerFrames() []string {
	const (
		cols = 32
		rows = 12
		cy   = 5.2
		cx   = 15.5
	)
	frames := make([]string, 8)
	for f := range frames {
		var grid [rows][cols]rune
		for y := range rows {
			for x := range cols {
				grid[y][x] = ' '
			}
		}
		// Twinkling stars in the sky corners.
		for i := range 18 {
			x := (i*11 + 3) % cols
			y := (i*7 + 1) % 6
			if math.Hypot(float64(x)-cx, float64(y)-cy) < 8.3 {
				continue
			}
			if (i+f)%4 == 0 {
				grid[y][x] = '·'
			} else if (i+f)%4 == 1 {
				grid[y][x] = '✦'
			}
		}
		// Half sun with moving scanline cutouts.
		for y := 0; y < 6; y++ {
			for x := 0; x < cols; x++ {
				dx, dy := float64(x)-cx, float64(y)-cy
				d := math.Hypot(dx, dy)
				if d <= 5.6 {
					row := y
					if d < 4.7 && (row+f)%3 == 0 {
						continue
					}
					glyph := '█'
					if d > 4.8 {
						glyph = '▓'
					}
					grid[y][x] = glyph
				} else if d <= 6.4 && (x+y+f)%2 == 0 {
					grid[y][x] = '░'
				}
			}
		}
		// Horizon and perspective grid.
		for x := range cols {
			grid[6][x] = '─'
		}
		phase := float64(f) / float64(len(frames))
		for y := 7; y < rows; y++ {
			t := float64(y-6) / float64(rows-5)
			half := 2 + t*14
			for x := range cols {
				u := (float64(x) - cx) / half
				if math.Abs(u) <= 1 {
					v := math.Mod(t*3+phase, 1)
					if v < .14 {
						grid[y][x] = '─'
					}
					for _, lane := range []float64{-.66, -.33, 0, .33, .66} {
						if math.Abs(u-lane) < .035+.035*t {
							grid[y][x] = '│'
						}
					}
				}
				edge := math.Abs(math.Abs(float64(x)-cx) - half)
				if edge < .75 {
					if float64(x) < cx {
						grid[y][x] = '╲'
					} else {
						grid[y][x] = '╱'
					}
				}
			}
		}
		var b strings.Builder
		for y := range rows {
			if y > 0 {
				b.WriteByte('\n')
			}
			b.WriteString(strings.TrimRight(string(grid[y][:]), " "))
		}
		frames[f] = b.String()
	}
	return frames
}
