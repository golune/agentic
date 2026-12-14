package theme

import (
	"image/color"
	"math"
)

var gumiInks = []color.Color{
	nil, rgb(0x192822), rgb(0x275431), rgb(0x58981e), rgb(0x8cd82f), rgb(0xd9ff56),
	rgb(0xffe8df), rgb(0xff9eba), rgb(0xcb3649), rgb(0xfffdff), rgb(0xff942e),
	rgb(0xe0def2), rgb(0xff4267), rgb(0x423548), rgb(0xffdf49),
}

// The reference has a 29-beat phrase at ten beats per second. The microphone
// moves from the lips to the chest before the wide final pose.
func gumiFrame(t float64, _ bool) sprite {
	var s sprite
	k := math.Mod(t, 2.9)
	beat := 2 * math.Pi * k / 2.9
	round := func(n float64) int { return int(math.Round(n)) }
	sway := round(2 * math.Sin(beat*2))
	bob := round(1.3 * math.Cos(beat*4))
	spread := Ease((k-1.43)/.72) * (1 - Ease((k-2.48)/.42))
	sing := 1 - Ease((k-.4)/.58) + Ease((k-2.49)/.41)
	// Flared ends and separate face-framing locks sway in counterpoint.
	s.dx, s.dy = sway, bob
	for _, d := range []int{-1, 1} {
		x := 32 + d*16
		tip := x + d*6 - round(2*math.Sin(beat*2-.5))
		s.poly(1, x, 10, x+d*7, 14, x+d*4, 16, x+d*5, 26, tip, 31, x+d*3, 31, x, 37, x-d*7, 32)
		s.poly(3, x, 11, x+d*6, 14, x+d*3, 16, x+d*4, 27, tip-d, 30, x+d*2, 29, x, 36, x-d*7, 31)
		s.poly(4, x, 12, x+d*5, 14, x+d*2, 16, x+d*3, 27, tip-d*2, 29, x+d, 28, x, 33, x-d*6, 29)
	}
	// White coat with a tangerine vest and lime tie.
	s.dx, s.dy = 0, 0
	s.poly(1, 16, 50, 19, 38, 28, 32, 36, 32, 45, 38, 48, 50)
	s.poly(9, 18, 50, 20, 39, 28, 34, 36, 34, 44, 39, 46, 50)
	s.poly(10, 24, 49, 26, 35, 38, 35, 40, 49)
	s.poly(3, 28, 36, 36, 36, 34, 40, 36, 46, 32, 49, 28, 46, 30, 40)
	s.line(32, 37, 32, 46, 1, 4)
	s.line(25, 36, 28, 39, 1, 14)
	s.line(39, 36, 36, 39, 1, 14)
	s.dx, s.dy = sway, bob
	// Crimson flight goggles, pale rims and reflected light.
	for _, d := range []int{-1, 1} {
		x := 32 + d*11
		s.oval(x, 9, 7, 7, 1)
		s.oval(x, 9, 6, 6, 9)
		s.oval(x, 8, 6, 5, 8)
		s.oval(x, 7, 5, 3, 12)
		s.line(x-3, 6, x, 5, 0, 9)
	}
	s.oval(32, 20, 19, 16, 1)
	s.oval(32, 20, 18, 15, 4)
	s.oval(32, 24, 15, 12, 7)
	s.oval(32, 24, 15, 11, 6)
	for _, d := range []int{-1, 1} {
		x := 32 + d*8
		for j := range 3 {
			s.line(x-2+j*2, 29, x-3+j*2, 31, 0, 7)
		}
		if d == 1 && sing > .52 || k > 1.39 && k < 1.53 {
			s.line(x-3, 25, x+4, 22, 1, 1)
			s.line(x-3, 25, x+4, 26, 1, 1)
		} else {
			s.oval(x, 23, 5, 5, 1)
			s.oval(x, 24, 5, 5, 1)
			s.oval(x, 24, 4, 4, 2)
			s.oval(x, 26, 3, 2, 4)
			s.oval(x, 23, 2, 3, 1)
			s.oval(x-2, 26, 1, 1, 5)
			s.line(x-4, 20, x+4, 19, 1, 1)
			s.oval(x+1, 22, 2, 2, 9)
		}
		s.poly(2, 32+d*15, 15, 32+d*17, 21, 32+d*16, 39, 32+d*12, 34, 32+d*13, 20)
		s.line(32+d*15, 19, 32+d*14, 35, 1, 4)
	}
	s.oval(32, 31, 3, 2+round(math.Sin(beat*5)), 8)
	s.line(31, 32, 33, 32, 0, 7)
	// Layered fringe and the long center point between the eyes.
	s.poly(2, 14, 17, 22, 10, 43, 9, 50, 18, 46, 26, 39, 15, 35, 24, 33, 21, 31, 26, 28, 16, 18, 25, 19, 19, 16, 22)
	s.poly(4, 14, 16, 23, 9, 42, 8, 49, 17, 46, 23, 39, 13, 35, 22, 33, 19, 31, 23, 28, 14, 19, 23, 21, 17, 16, 20)
	s.poly(5, 18, 14, 23, 9, 29, 8, 26, 11, 24, 10, 23, 12)
	s.line(38, 9, 42, 11, 1, 5)
	// Sleeves unfold from a clasp to the sides. Offset the microphone from
	// the wrist so it remains visible at both ends of the gesture.
	s.dx, s.dy = 0, 0
	for _, d := range []int{-1, 1} {
		x := 32 + d*round(9-6*sing+18*spread) + round(sing*float64(sway))
		y := 44 - round(6*sing+13*spread) + bob
		s.line(32+d*10, 39, x, y, 4, 1)
		s.line(32+d*10, 39, x, y, 3, 11)
		s.line(32+d*10, 38, x, y-1, 2, 9)
		s.oval(x, y, 3, 3, 13)
		s.oval(x, y, 2, 2, 6)
		if d < 0 {
			mx, my := x+round(2*sing-2*spread), y-5+round(6*spread)
			s.line(x, y+1, mx, my, 1, 1)
			s.oval(mx, my, 3, 3, 1)
			s.oval(mx, my, 2, 2, 13)
			s.line(mx-1, my-1, mx+1, my-1, 0, 11)
		}
	}
	return s
}
