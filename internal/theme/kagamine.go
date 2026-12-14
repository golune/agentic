package theme

import (
	"image/color"
	"math"
)

// Ink indices 1–5 outline and shade the hair, 6–9 are skin, blush,
// mouth and white. Deep navy and turquoise give the eyes contrast.
var kagamineInks = []color.Color{
	nil, rgb(0x391c20), rgb(0xae4823), rgb(0xff9328), rgb(0xffd325), rgb(0xfff684),
	rgb(0xffe4c7), rgb(0xffab83), rgb(0x973f48), rgb(0xffffff), rgb(0x292536),
	rgb(0x1d91bf), rgb(0x81faff), rgb(0xced3f0), rgb(0xff8893), rgb(0x562908),
}

// One performance per half cycle. The exchange is centered on the seam
// where the old singer has vanished and the next is still inside the vortex.
func kagamineFrame(t float64, _ bool) sprite {
	const solo = 5.6
	part := math.Mod(t, 2*solo)
	rin := part < solo
	local := math.Mod(part, solo)
	distance := min(local, solo-local)
	singer := sibling(local, rin)
	if t < solo/2 || distance >= 1.05 {
		return singer
	}
	// Use a continuous local clock through both directions of the exchange.
	return portal(singer, math.Remainder(t, solo), distance)
}

func sibling(t float64, rin bool) sprite {
	var s sprite
	beat := 2 * math.Pi * t / 2.8
	sway := int(math.Round(2 * math.Sin(beat)))
	bob := int(math.Round(math.Cos(beat * 2)))
	cheer := Ease((t-1.2)/.5) * (1 - Ease((t-3.6)/.65))
	if !rin {
		cheer = 1 - cheer
	}
	// Flipped bob or high ponytail behind the headphones.
	s.dx, s.dy = sway, bob
	if rin {
		for _, d := range []int{-1, 1} {
			x := 32 + d*13
			s.poly(2, x, 14, x+d*3, 24, x+d*8, 34, x+d*4, 33, x+d*6, 38, x-d*6, 34)
			s.poly(3, x, 16, x+d*2, 25, x+d*6, 33, x+d*2, 32, x+d*4, 36, x-d*3, 33)
			s.line(x, 23, x+d*2, 31, 1, 4)
		}
	} else {
		s.poly(2, 39, 9, 48, 4, 54, 4+sway, 50, 8, 57, 12+sway, 48, 14, 51, 18, 38, 15)
		s.poly(4, 40, 10, 51, 5+sway, 47, 9, 54, 12+sway, 44, 12, 48, 16, 40, 14)
	}
	// Sailor collar and ribbon or necktie.
	s.dx, s.dy = 0, 0
	s.poly(1, 15, 49, 18, 39, 27, 33, 37, 33, 46, 39, 49, 49)
	s.poly(9, 17, 49, 20, 39, 27, 35, 37, 35, 44, 39, 47, 49)
	s.poly(10, 20, 38, 26, 34, 38, 34, 44, 38, 32, 45)
	for _, d := range []int{-1, 1} {
		s.line(32+d*10, 38, 32, 43, 0, 4)
	}
	if rin {
		s.poly(3, 24, 40, 32, 43, 40, 40, 39, 48, 32, 45, 25, 48)
		s.poly(4, 25, 41, 32, 43, 39, 41, 38, 46, 32, 44, 26, 46)
		s.oval(32, 44, 2, 2, 3)
	} else {
		s.poly(3, 28, 41, 36, 41, 34, 44, 36, 49, 28, 49, 30, 44)
		s.line(32, 42, 32, 48, 1, 4)
	}
	// Raised hands swing outward on the chorus. Rin waves in the verse.
	for _, d := range []int{-1, 1} {
		raise := cheer
		if rin && d < 0 {
			raise = 1
		}
		x := 32 + d*(16+int(math.Round(8*raise))+int(math.Round(2*math.Sin(beat*3))))
		y := 44 - int(math.Round(20*raise)) + bob
		s.line(32+d*12, 41, x, y, 4, 1)
		s.line(32+d*12, 41, x, y, 3, 10)
		s.line(x-d*2, y+3, x+d*3, y+1, 1, 4)
		s.oval(x, y-2, 3, 3, 1)
		s.oval(x, y-2, 2, 2, 6)
		if raise > .7 {
			for _, f := range []int{-1, 1} {
				s.line(x+f, y-3, x+3*f, y-7, 1, 6)
			}
		}
	}
	s.dx, s.dy = sway, bob
	s.oval(32, 21, 16, 15, 1)
	s.oval(32, 21, 15, 15, 3)
	s.oval(32, 19, 15, 13, 4)
	s.oval(32, 25, 14, 12, 7)
	s.oval(32, 25, 13, 11, 6)
	for _, d := range []int{-1, 1} {
		x := 32 + d*7
		s.oval(x, 30, 3, 1, 7)
		if math.Mod(t, 2.8) > 2.53 || rin && t > .4 && t < 1.15 {
			s.line(x-3, 26, x, 24, 1, 1)
			s.line(x, 24, x+3, 26, 1, 1)
		} else {
			s.oval(x, 25, 4, 5, 9)
			s.oval(x, 25, 3, 5, 10)
			s.oval(x, 26, 2, 4, 11)
			s.oval(x, 24, 2, 3, 10)
			s.line(x-3, 21, x+3, 21, 1, 1)
			s.line(x-2, 23, x-1, 23, 1, 9)
			s.line(x-1, 28, x+1, 28, 0, 12)
		}
		s.oval(32+d*15, 24, 2, 5, 10)
		s.line(32+d*16, 21, 32+d*16, 26, 1, 9)
	}
	s.smile(32, 31, cheer > .7 && math.Sin(beat*2) > .1, 8, 14)
	if rin {
		s.poly(3, 17, 16, 27, 10, 45, 12, 49, 20, 43, 19, 45, 22, 27, 17, 29, 20, 20, 17, 17, 25)
		s.poly(4, 17, 15, 27, 9, 44, 11, 47, 18, 41, 16, 43, 20, 25, 14, 27, 18, 20, 15, 17, 21)
		s.line(20, 13, 24, 14, 0, 9)
		s.line(19, 16, 23, 17, 0, 9)
		s.line(32, 13, 39, 16, 1, 5)
		// Oversized white rabbit-ear bow.
		for _, d := range []int{-1, 1} {
			x := 32 + d*(14+sway)
			s.poly(2, 32, 7, x-d*6, 0, x, 0, x-d*3, 10, 32+d*5, 13, 32, 10)
			s.poly(13, 32, 8, x-d*6, 1, x, 1, x-d*4, 10, 32+d*5, 12, 32, 9)
			s.poly(9, 32, 7, x-d*6, 1, x, 1, x-d*4, 8, 32+d*5, 11)
		}
		s.oval(32, 8, 3, 3, 9)
	} else {
		// Len's tall swept forelock and star-shaped fringe.
		s.poly(2, 16, 16, 12, 24, 20, 21, 27, 16, 35, 22, 35, 17, 44, 22, 52, 21, 46, 16, 38, 8, 39, 0, 30, 6, 22, 3, 24, 11)
		s.poly(3, 17, 16, 14, 22, 21, 19, 27, 14, 34, 20, 33, 15, 43, 20, 50, 20, 45, 16, 37, 8, 38, 1, 30, 7, 23, 5, 25, 12)
		s.poly(4, 17, 16, 16, 20, 21, 17, 27, 12, 32, 17, 31, 12, 43, 18, 48, 19, 42, 13, 36, 8, 37, 1, 30, 8, 24, 6, 25, 12)
		s.poly(5, 29, 10, 36, 3, 34, 10, 31, 13)
		s.line(20, 15, 23, 12, 1, 5)
	}
	s.line(45, 27, 42, 32, 0, 10)
	s.line(42, 32, 39, 32, 1, 10)
	if cheer > .7 {
		for _, d := range []int{-1, 1} {
			x := 32 + d*24
			y := 9 + int(math.Round(3*math.Sin(beat*2+float64(d))))
			s.oval(x-2, y, 2, 2, 14)
			s.oval(x+2, y, 2, 2, 14)
			s.poly(14, x-4, y, x+4, y, x, y+6)
		}
	}
	return s
}

// Shaded elliptical spiral with a bright rim and orbiting embers. Project
// the performer into the opening, then reverse depth for the next singer.
func portal(actor sprite, t, distance float64) sprite {
	var s sprite
	open := Ease((1.05 - distance) / .48)
	scale := Ease((distance - .06) / .76)
	rx, ry := 22*open, 23*math.Sqrt(open)
	for y := range 48 {
		for x := range 64 {
			u, v := (float64(x)-31.5)/rx, (float64(y)-23.5)/ry
			r := math.Hypot(u, v)
			if r > 1.07 {
				continue
			}
			a := math.Atan2(v, u)
			stripe := math.Sin(17*r + 3*a - 12*t + math.Sin(5*a+7*t))
			ink := byte(15)
			switch {
			case r > .97:
				ink = 4
			case r > .92 || stripe > .96:
				ink = 9
			case stripe > .68:
				ink = 5
			case stripe > .27:
				ink = 4
			case stripe > -.4:
				ink = 3
			case r < .22:
				ink = 1
			}
			s.put(x, y, ink)
		}
	}
	if scale > .01 {
		pixels := actor.raster(64, 48)
		sn, cs := math.Sincos((1 - scale) * 1.6)
		for y := range 48 {
			for x := range 64 {
				u, v := (float64(x)-31.5)/scale, (float64(y)-23.5)/scale
				i, j := int(math.Round(31.5+cs*u-sn*v)), int(math.Round(23.5+sn*u+cs*v))
				if i >= 0 && j >= 0 && i < 64 && j < 48 && pixels[j][i] != 0 {
					s.put(x, y, pixels[j][i])
				}
			}
		}
	}
	for i := range int(open * 32) {
		a := float64(i)*2.4 + t*5
		x := 32 + int((rx+float64(i%10))*math.Cos(a))
		y := 24 + int((ry+float64(i%5))*math.Sin(a))
		s.oval(x, y, i%2, i%2, []byte{4, 5, 9}[i%3])
	}
	return s
}
