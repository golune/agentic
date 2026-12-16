package theme

import "testing"

func TestCatalog(t *testing.T) {
	if Lookup("unknown").ID != Matte || Lookup(Matte).Palette == Lookup(Miku).Palette {
		t.Fatal("palette fallback")
	}
	seen := map[ID]bool{}
	for _, d := range All() {
		if seen[d.ID] || d.Label == "" || d.ID == "" || Lookup(d.ID) != d {
			t.Fatal(d.ID)
		}
		seen[d.ID] = true
		c := d.Character
		if c == nil {
			continue
		}
		for _, intro := range []bool{false, true} {
			first := c.Pixels(0, intro)
			animated := false
			for i := range 100 {
				frame := c.Pixels(float64(i)/20, intro)
				animated = animated || first != frame
				for _, row := range frame {
					for _, ink := range row {
						if int(ink) >= len(c.Inks) {
							t.Fatalf("%s invalid ink %d", d.ID, ink)
						}
					}
				}
			}
			if !animated {
				t.Fatalf("%s static", d.ID)
			}
		}
	}
}

func TestKagamineExchange(t *testing.T) {
	c := Lookup(Kagamine).Character
	rin, lenFrame := c.Pixels(2, false), c.Pixels(7.6, false)
	if rin == lenFrame || rin != sibling(2, true).raster(64, 48) || lenFrame != sibling(2, false).raster(64, 48) {
		t.Fatal("expected alternating singers")
	}
	if rin != c.Pixels(13.2, false) {
		t.Fatal("Rin did not return")
	}
	// The seam is completely covered by the portal. There is no second
	// character underneath, and the swirl keeps moving through the exchange.
	for _, at := range []float64{5.6, 11.2} {
		f := c.Pixels(at, false)
		if f != portal(sprite{}, 0, 0).pix || f == c.Pixels(at+.04, false) {
			t.Fatal("portal seam", at)
		}
	}
}

func TestSmileSurvivesResampling(t *testing.T) {
	for _, h := range []int{12, 14, 17, 20, 24} {
		w := h * 8 / 3
		for _, id := range []ID{Gumi, Kagamine} {
			for _, sec := range []float64{0, .2, .6, 1.2, 2.25, 6.82, 7.7, 8.9} {
				s := Lookup(id).Character.frame(sec, false)
				m := s.mouth
				x, y := (m.x*w+32)/64, m.y*2*h/48
				p := s.raster(w, 2*h)
				if m.line == 0 || p[y+1][x] == 0 || (p[y][x] == m.line) != m.open {
					t.Fatalf("%s at %.2f, height %d", id, sec, h)
				}
			}
		}
	}
}

func TestExistingCharacterSampling(t *testing.T) {
	for _, id := range []ID{Miku, Teto} {
		c := Lookup(id).Character
		for _, h := range []int{6, 12, 17, 20, 24} {
			w := h * 8 / 3
			src := c.frame(.7, false)
			dst := c.PixelsAtSize(.7, false, w, 2*h)
			for y := range 2 * h {
				for x := range w {
					if m := src.mouth; m.line != 0 && (y == m.y*2*h/48 || y == m.y*2*h/48+1) && abs(x-(m.x*w+32)/64) <= max(1, (3*w+32)/64) {
						continue // Mouth curves are drawn after sampling.
					}
					if dst[y][x] != src.pix[(2*y+1)*12/h][(2*x+1)*32/w] {
						t.Fatalf("%s changed at %d,%d", id, x, y)
					}
				}
			}
		}
	}
}

func TestTetoScowl(t *testing.T) {
	for _, h := range []int{24, 34, 40, 48} {
		w := h * 4 / 3
		for i := range 108 {
			s := tetoFrame(float64(i)/24, i < 10)
			m := s.mouth
			x, y := (m.x*w+32)/64, m.y*h/48
			half := (3*w + 32) / 64
			p := s.raster(w, h)
			if !m.frown || p[y][x] != m.line || p[y+1][x-half] != m.line || p[y+1][x+half] != m.line {
				t.Fatalf("lost frown at height %d frame %d", h, i)
			}
		}
	}
}
