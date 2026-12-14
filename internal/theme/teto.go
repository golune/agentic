package theme

import (
	"image/color"
	"math"
)

// Crimson hair, oxblood shadows, a pearl-grey tunic and brass trim.
// The pose and two-beat bounce are based on the supplied teto.gif.
var tetoInks = []color.Color{
	nil, rgb(0x241520), rgb(0x740b24), rgb(0xa32846), rgb(0xdf385b), rgb(0xff8294),
	rgb(0xffe6e8), rgb(0xf4a9b9), rgb(0xffc665), rgb(0xfffdff),
	rgb(0x48404d), rgb(0xada7b1), rgb(0xf9d8df),
}

func tetoFrame(t float64, intro bool) sprite {
	var s sprite
	// Two dips per 22-frame loop. The drills trail the head and the
	// foreground hand hits the beat slightly ahead of it.
	phase := 2 * math.Pi * t / 1.47
	round := func(x float64) int { return int(math.Round(x)) }
	sway := round(1.6 * math.Sin(phase))
	bob := round(1.5 * math.Cos(2*phase))
	s.dx = sway
	s.dy = bob
	for _, side := range []int{-1, 1} {
		swing := round(2 * math.Sin(phase-.55))
		// Each overlapping coil tapers and turns in toward the neck.
		for i := 3; i >= 0; i-- {
			x := 26 + side*(18-i) + swing*i/3
			y := 10 + 5*i + round(1.3*math.Cos(2*phase-.5*float64(i+1)))
			w := 8 - i
			s.oval(x, y, w, 6, 1)
			s.oval(x, y, w-1, 5, 2)
			s.poly(3, x-side*(w-1), y-1, x+side*(w-1), y-4, x+side*(w-1), y+1, x-side*(w-2), y+5)
			s.line(x-side*(w-3), y+3, x+side*(w-2), y-1, 1, 4)
			s.line(x+side*(w-4), y, x+side*(w-2), y-1, 0, 5)
			if i == 0 {
				s.oval(x, y-3, 5, 1, 2)
			}
		}
	}
	// High collar, double buttons, epaulettes and diagonal strap.
	s.dx = sway / 2
	s.dy = bob / 2
	s.poly(1, 7, 50, 10, 36, 21, 30, 31, 30, 43, 36, 46, 50)
	s.poly(11, 9, 50, 12, 36, 23, 31, 30, 31, 41, 36, 44, 50)
	s.poly(10, 20, 32, 33, 32, 32, 36, 26, 40, 21, 36)
	s.line(32, 35, 31, 49, 1, 3)
	for _, side := range []int{-1, 1} {
		x := 26 + side*12
		s.line(x-side*4, 33, x+side*3, 36, 3, 1)
		s.line(x-side*4, 33, x+side*3, 36, 2, 8)
		s.line(x-side*4, 32, x+side*3, 35, 0, 9)
		for _, y := range []int{40, 45} {
			s.oval(26+side*5, y, 2, 2, 10)
			s.oval(26+side*5, y, 1, 1, 8)
		}
	}
	s.line(37, 34, 21, 50, 2, 1)
	s.line(37, 34, 21, 50, 0, 10)
	s.line(28, 40, 30, 42, 0, 9)
	// Single curled forelock, ribbon and pointed fringe.
	s.dx = sway
	s.dy = bob
	s.oval(26, 18, 15, 15, 1)
	s.oval(26, 18, 14, 14, 2)
	s.oval(26, 16, 14, 12, 4)
	s.oval(26, 22, 12, 10, 7)
	s.oval(26, 22, 12, 9, 6)
	for _, side := range []int{-1, 1} {
		x := 26 + side*6
		s.oval(x, 25, 3, 1, 7)
		if math.Mod(t, 4.41) > 4.25 {
			s.line(x-3, 21, x+3, 21, 1, 1)
			continue
		}
		s.oval(x, 21, 4, 4, 9)
		s.oval(x, 21, 3, 4, 1)
		s.oval(x, 22, 2, 3, 3)
		s.oval(x, 21, 1, 2, 1)
		s.line(x-side*3, 18, x+side*4, 17, 1, 1)
		s.poly(9, x-2, 19, x-1, 19, x-1, 21, x-2, 21)
		s.line(x, 24, x+1, 24, 0, 5)
	}
	s.poly(2, 24, 27, 28, 27, 27, 29, 25, 29)
	s.line(27, 28, 28, 27, 0, 2)
	s.poly(2, 12, 15, 22, 6, 31, 6, 40, 14, 38, 31, 33, 16, 25, 12, 28, 19, 20, 14, 15, 20, 15, 34, 11, 23)
	s.poly(4, 12, 15, 21, 6, 28, 5, 38, 11, 39, 16, 25, 10, 27, 17, 21, 12, 14, 19, 14, 28, 12, 22)
	s.poly(3, 21, 7, 24, 5, 29, 5, 37, 14, 26, 9, 26, 15, 21, 12)
	s.line(15, 13, 19, 9, 0, 5)
	s.line(25, 6, 25+sway, 2, 1, 2)
	s.line(25+sway, 2, 22+sway, 1, 1, 3)
	s.line(22+sway, 1, 20+sway, 3, 0, 4)
	s.poly(9, 27, 6, 31, 0, 31, 5, 37, 4, 33, 8)
	// A foreshortened fist with a dark cuff, four knuckles and extended thumb.
	s.dx = round(1.3 * math.Sin(phase+.8))
	s.dy = round(3 * math.Cos(2*phase+.55))
	if intro {
		s.dy += round(22 * (1 - Ease(t/.35)))
	}
	s.oval(49, 24, 12, 11, 1)
	s.oval(49, 23, 11, 10, 10)
	s.oval(50, 25, 11, 10, 1)
	s.line(54, 29, 54, 42, 4, 1)
	s.line(54, 29, 54, 42, 3, 12)
	s.line(56, 35, 56, 41, 0, 6)
	for i := 0; i < 4; i++ {
		y := 20 + i*4
		x := 42 + abs(i-2)
		s.line(x, y, 55, y-1, 3, 7)
		s.line(x, y, 55, y-1, 2, 12)
		s.line(x, y-1, 54, y-2, 0, 6)
		s.line(56, y, 57, y, 0, 6)
	}
	s.line(46, 34, 51, 34, 0, 7)
	return s
}
