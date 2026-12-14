package theme

import (
	"image/color"
	"math"
)

var mikuInks = []color.Color{
	nil,
	color.RGBA{13, 21, 48, 255}, color.RGBA{13, 81, 109, 255}, color.RGBA{11, 158, 175, 255},
	color.RGBA{39, 222, 209, 255}, color.RGBA{140, 255, 239, 255}, color.RGBA{255, 226, 215, 255},
	color.RGBA{255, 173, 175, 255}, color.RGBA{254, 70, 155, 255}, color.RGBA{244, 255, 255, 255},
	color.RGBA{51, 45, 88, 255}, color.RGBA{152, 194, 222, 255}, color.RGBA{228, 58, 126, 255},
}

func mikuFrame(t float64, intro bool) sprite {
	var s sprite
	beat := math.Sin(t * 4)
	reach := math.Pow(max(0, math.Cos(t*2.3-1.7)), 4)
	if intro {
		reach = Ease(min(1, t*2.6)) * (1 - Ease((t-1.05)*2))
	}
	bob := int(math.Round(beat))
	sway := int(math.Round(3 * math.Sin(3*t)))
	// Twin tails, striped headset clips and silver jacket.
	for _, sign := range []int{-1, 1} {
		x := 29 + sign*14
		s.poly(2, x, 10, x+sign*8, 7, x+sign*13, 19, x+sign*12+sway, 34, x+sign*15+sway, 43, x+sign*5+sway, 39, x, 30)
		s.poly(3, x, 10, x+sign*7, 8, x+sign*11, 17, x+sign*10+sway, 33, x+sign*14+sway, 41, x+sign*6+sway, 36, x, 28)
		s.poly(4, x, 10, x+sign*6, 8, x+sign*10, 15, x+sign*8+sway, 27, x+sign*10+sway, 36, x+sign*4, 24)
		s.line(x+sign*6, 11, x+sign*8, 16, 0, 5)
		s.line(x, 7+bob, x+sign*3, 17+bob, 3, 1)
		s.line(x, 7+bob, x+sign*3, 17+bob, 1, 8)
	}
	s.poly(1, 10, 48, 13, 39, 24, 34, 34, 34, 45, 39, 49, 48)
	s.poly(11, 16, 48, 19, 38, 26, 34, 32, 34, 40, 38, 43, 48)
	s.poly(9, 18, 38, 26, 35, 29, 38, 24, 43)
	s.poly(9, 40, 38, 32, 35, 29, 38, 34, 43)
	s.poly(2, 25, 38, 33, 38, 31, 42, 34, 48, 24, 48, 27, 42)
	s.poly(4, 27, 38, 31, 38, 29, 42, 31, 48, 26, 48, 29, 42)
	// Head and shifting fringe.
	s.dy = bob
	s.dx = int(math.Round(2 * math.Sin(t*3)))
	s.oval(29, 19, 17, 17, 1)
	s.oval(29, 19, 16, 16, 3)
	s.oval(29, 17, 15, 14, 4)
	s.oval(29, 24, 14, 12, 7)
	s.oval(29, 24, 13, 11, 6)
	blink := math.Mod(t, 4.8)
	for _, sign := range []int{-1, 1} {
		x := 29 + sign*7
		s.oval(x, 29, 3, 1, 7)
		if sign < 0 && (blink < .63 || reach > .72) || blink > 4.58 {
			s.line(x-3, 25, x, 23, 1, 1)
			s.line(x, 23, x+3, 25, 1, 1)
		} else {
			s.oval(x, 24, 4, 5, 9)
			s.oval(x, 24, 3, 5, 1)
			s.oval(x, 25, 2, 4, 3)
			s.oval(x, 23, 2, 3, 1)
			s.line(x-3, 20, x+3, 20, 1, 1)
			s.line(x+sign*3, 20, x+sign*5, 18, 0, 1)
			s.oval(x-1, 22, 1, 1, 9)
			s.line(x-1, 27, x+1, 27, 0, 5)
		}
	}
	s.poly(12, 26, 30, 32, 30, 30, 33, 28, 33)
	s.line(28, 32, 30, 32, 0, 7)
	s.poly(3, 13, 15, 21, 7, 36, 6, 44, 14, 44, 29, 38, 15, 32, 19, 31, 14, 20, 23, 23, 15, 15, 27)
	s.poly(4, 14, 13, 22, 5, 35, 5, 44, 13, 43, 24, 38, 12, 33, 17, 32, 11, 22, 20, 25, 12, 15, 24)
	s.poly(5, 17, 11, 23, 6, 31, 5, 26, 8, 25, 7, 22, 10)
	s.line(34, 7, 37, 8, 0, 5)
	s.line(16, 15, 18, 13, 1, 8)
	s.line(13, 23, 15, 29, 2, 1)
	s.line(14, 27, 18, 31, 0, 1)
	s.line(18, 31, 21, 31, 1, 1)
	// The hand swings toward the lens and fans into a V. Draw an outline
	// pass first so the palm and fingers meet without seams.
	s.dx = int(math.Round(2 * (1 - reach)))
	s.dy = int(math.Round(11*(1-reach))) + bob
	spread := 3 + int(math.Round(3*reach))
	for _, pass := range []int{1, 0} {
		c := byte(6)
		if pass == 1 {
			c = 1
		}
		s.line(50, 34, 49-spread, 15, 2+pass, c)
		s.line(53, 33, 53+spread, 12, 2+pass, c)
		s.line(49, 37, 39, 32, 2+pass, c)
		s.oval(51, 36, 7+pass, 8+pass, c)
		s.line(52, 39, 54, 48, 4+pass, c)
	}
	s.line(53, 31, 55, 34, 1, 7)
	s.line(56, 31, 57, 33, 1, 7)
	s.line(49, 36, 52, 34, 0, 12)
	s.poly(10, 45, 42, 58, 39, 62, 48, 47, 48)
	s.line(46, 43, 58, 40, 1, 4)
	s.line(51, 45, 56, 44, 0, 8)
	return s
}
