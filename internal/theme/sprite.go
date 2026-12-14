package theme

import "image/color"

// Character pairs a procedural animation with its indexed colors. Index zero
// is transparent. Each frame is independent of prior frames and terminal size.
type Character struct {
	Inks  []color.Color
	frame func(seconds float64, intro bool) sprite
}

func (c *Character) Pixels(seconds float64, intro bool) [48][64]byte {
	return c.frame(seconds, intro).pix
}

func Ease(v float64) float64 { v = max(0, min(1, v)); return v * v * (3 - 2*v) }

// Original 64 by 48 pixel choreography. Coordinates are in design pixels,
// with independent transforms for hair, face, eyelids and foreground glove.
type sprite struct {
	pix    [48][64]byte
	dx, dy int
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
