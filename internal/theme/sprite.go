package theme

import "image/color"

// Character pairs a procedural animation with its indexed colors. Index zero
// is transparent. Each frame is independent of prior frames and terminal size.
type Character struct {
	Inks  []color.Color
	frame func(seconds float64, intro bool) sprite
}

func (c *Character) Pixels(seconds float64, intro bool) [48][64]byte {
	return c.PixelsAtSize(seconds, intro, 64, 48)
}

func Ease(v float64) float64 { v = max(0, min(1, v)); return v * v * (3 - 2*v) }

// Original 64 by 48 pixel choreography. Coordinates are in design pixels,
// with independent transforms for hair, face, eyelids and foreground glove.
type sprite struct {
	pix    [48][64]byte
	dx, dy int
	mouth  expression
}

func (s *sprite) put(x, y int, c byte) {
	x += s.dx
	y += s.dy
	if x >= 0 && y >= 0 && x < 64 && y < 48 {
		s.pix[y][x] = c
	}
}
func (s *sprite) oval(x, y, a, b int, c byte) {
	for j := -b; j <= b; j++ {
		for i := -a; i <= a; i++ {
			if i*i*b*b+j*j*a*a <= a*a*b*b {
				s.put(x+i, y+j, c)
			}
		}
	}
}
func (s *sprite) line(x, y, u, v, r int, c byte) {
	n := max(1, max(abs(x-u), abs(y-v)))
	for i := 0; i <= n; i++ {
		s.oval(x+(u-x)*i/n, y+(v-y)*i/n, r, r, c)
	}
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func (s *sprite) poly(c byte, points ...int) {
	for y := 0; y < 48; y++ {
		var xs [32]int
		n := 0
		for i := 0; i < len(points); i += 2 {
			j := (i + 2) % len(points)
			a, b := points[i+1], points[j+1]
			if (a > y) == (b > y) {
				continue
			}
			x := points[i] + (points[j]-points[i])*(y-a)/(b-a)
			k := n
			for k > 0 && xs[k-1] > x {
				xs[k] = xs[k-1]
				k--
			}
			xs[k] = x
			n++
		}
		for i := 0; i+1 < n; i += 2 {
			for x := xs[i]; x <= xs[i+1]; x++ {
				s.put(x, y, c)
			}
		}
	}
}

// Keep the corners of a small mouth visible during bobbing. Sampling
// individual rows of a two-pixel curve can leave just two isolated dots.
type expression struct {
	x, y         int
	open, frown  bool
	line, tongue byte
}

func (s *sprite) smile(x, y int, open bool, line, tongue byte) {
	s.mouth = expression{x: x + s.dx, y: y + s.dy, open: open, line: line, tongue: tongue}
}

// PixelsAtSize samples the art at the terminal's half-block resolution.
// Fine facial features are inked at the destination resolution.
func (c *Character) PixelsAtSize(seconds float64, intro bool, w, h int) [48][64]byte {
	return c.frame(seconds, intro).raster(w, h)
}

func (s sprite) raster(w, h int) [48][64]byte {
	w, h = min(w, 64), min(h, 48)
	var dst sprite
	for j := range h {
		for i := range w {
			dst.pix[j][i] = s.pix[(2*j+1)*24/h][(2*i+1)*32/w]
		}
	}
	m := s.mouth
	if m.line != 0 {
		x, y := (m.x*w+32)/64, m.y*h/48
		half := max(1, (3*w+32)/64)
		if m.open {
			dst.line(x-half, y, x+half, y, 0, m.line)
			dst.line(x-half+1, y+1, x+half-1, y+1, 0, m.tongue)
		} else {
			corners, center := y, y+1
			if m.frown {
				corners, center = center, corners
			}
			dst.put(x-half, corners, m.line)
			dst.put(x+half, corners, m.line)
			dst.line(x-half+1, center, x+half-1, center, 0, m.line)
		}
	}
	return dst.pix
}
