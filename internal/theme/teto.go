package theme

import (
	"image/color"
	"math"
)

// Crimson hair and a slate-blue uniform with rose piping.
// The foreground gesture leads the two-beat bounce.
var tetoInks = []color.Color{
	nil, rgb(0x241520), rgb(0x740b24), rgb(0xa32846), rgb(0xdf385b), rgb(0xff8294),
	rgb(0xffe6e8), rgb(0xf4a9b9), rgb(0xffc665), rgb(0xfffdff),
	rgb(0x304051), rgb(0x597486), rgb(0xf9d8df),
	rgb(0xdf667c), rgb(0x42596a), rgb(0x91acbc),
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
	// The far arm hangs down. The near elbow follows the rising fist
	// while the shoulder stays anchored to the bodice.
	s.dx, s.dy = sway/2, bob/2
	s.line(13, 37, 8, 44, 5, 1)
	s.line(13, 37, 8, 44, 4, 7)
	s.line(13, 37, 9, 42, 3, 6)
	s.line(9, 42, 5, 49, 5, 10)
	s.line(9, 42, 5, 49, 4, 14)
	s.line(12, 44, 6, 40, 1, 13)

	handX := round(1.3 * math.Sin(phase+.8))
	lift := round(3 * math.Cos(2*phase+.55))
	if intro {
		lift += round(25 * (1 - Ease(t/.35)))
	}
	handY := lift - 3
	// Keep the elbow outside the wrist. The forearm folds inward toward
	// the face, with the thumb passing in front of the sleeve.
	ex, ey := 55+handX, 41+lift/2
	s.line(36, 36, ex-s.dx, ey-s.dy, 5, 1)
	s.line(36, 36, ex-s.dx, ey-s.dy, 4, 7)
	s.line(36, 35, ex-s.dx, ey-s.dy, 3, 6)
	// The detached sleeve starts partway down the upper arm.
	ax, ay := (ex-s.dx+36)/2, (ey-s.dy+36)/2
	s.line(ax, ay, ex-s.dx, ey-s.dy, 5, 10)
	s.line(ax+1, ay, ex-s.dx, ey-s.dy, 4, 14)
	s.line(ax-2, ay+4, ax+1, ay-4, 1, 13)
	// Sleeveless bodice, center placket and dark metal buttons.
	s.poly(10, 13, 49, 15, 33, 21, 30, 31, 30, 37, 33, 39, 49)
	s.poly(11, 15, 49, 16, 34, 21, 31, 31, 31, 36, 34, 37, 49)
	s.poly(13, 24, 36, 28, 36, 28, 49, 24, 49)
	for _, y := range []int{39, 45} {
		s.oval(26, y, 1, 1, 10)
		s.put(26, y-1, 15)
	}
	// V neckline, pointed collar and flap pockets.
	s.poly(7, 20, 30, 32, 30, 26, 38)
	s.poly(6, 21, 31, 31, 31, 26, 37)
	for _, d := range []int{-1, 1} {
		s.poly(10, 26, 37, 26+d*6, 31, 26+d*9, 32, 26+d*7, 40)
		s.poly(11, 26+d*2, 36, 26+d*6, 31, 26+d*8, 32, 26+d*7, 38)
		s.line(26+d*7, 32, 26+d*4, 37, 0, 13)
		x := 26 + d*7
		s.poly(10, x-4, 39, x+4, 39, x+4, 45, x+2, 47, x-2, 47, x-4, 45)
		s.poly(14, x-3, 40, x+3, 40, x+3, 45, x+2, 46, x-2, 46, x-3, 45)
		s.line(x-2, 40, x+2, 40, 1, 11)
		s.line(x-3, 42, x+3, 42, 0, 10)
		s.oval(x, 40, 1, 1, 13)
	}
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
		if math.Mod(t, 4.41) <= 4.25 {
			s.oval(x, 22, 4, 3, 9)
			s.oval(x, 22, 2, 3, 3)
			s.oval(x, 21, 1, 2, 1)
			s.line(x, 24, x+1, 24, 0, 5)
			s.line(x, 22, x+side, 22, 0, 9)
		}
		// Cut the eyes on a diagonal, pinching the brows at the nose.
		s.poly(6, x-side*4, 17, x+side*4, 16, x+side*4, 19, x-side*4, 23)
		s.line(x-side*3, 21, x+side*4, 18, 1, 1)
		s.line(x-side*3, 19, x+side*3, 15, 1, 2)
	}
	// Tight, downturned scowl.
	s.mouth = expression{x: 26 + sway, y: 27 + bob, frown: true, line: 2}
	s.poly(2, 12, 15, 22, 6, 31, 6, 40, 14, 38, 31, 33, 16, 25, 12, 28, 19, 20, 14, 15, 20, 15, 34, 11, 23)
	s.poly(4, 12, 15, 21, 6, 28, 5, 38, 11, 39, 16, 25, 10, 27, 17, 21, 12, 14, 19, 14, 28, 12, 22)
	s.poly(3, 21, 7, 24, 5, 29, 5, 37, 14, 26, 9, 26, 15, 21, 12)
	s.line(15, 13, 19, 9, 0, 5)
	s.line(25, 6, 25+sway, 2, 1, 2)
	s.line(25+sway, 2, 22+sway, 1, 1, 3)
	s.line(22+sway, 1, 20+sway, 3, 0, 4)
	s.poly(9, 27, 6, 31, 0, 31, 5, 37, 4, 33, 8)
	// Bend the sleeve back up over the upper arm, behind the knuckles.
	s.dx, s.dy = 0, 0
	wx, wy := 46+handX, 29+handY
	s.line(ex, ey, wx, wy, 7, 1)
	s.line(ex, ey, wx, wy, 6, 10)
	s.line(ex-1, ey-1, wx-1, wy, 5, 14)
	s.line(ex-4, ey+1, wx-4, wy+1, 1, 11)
	s.dx, s.dy = handX, handY
	s.line(45, 38, 54, 31, 1, 13)
	// A foreshortened fist with a dark cuff, four knuckles and extended thumb.
	s.oval(49, 24, 12, 11, 1)
	s.oval(49, 23, 11, 10, 11)
	s.oval(50, 24, 11, 10, 13)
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
