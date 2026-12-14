package theme

import "testing"

func TestCatalog(t *testing.T) {
	if Lookup("unknown").ID != Dark || Lookup(Dark).Palette == Lookup(Light).Palette {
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
	if rin == lenFrame || rin != sibling(2, true).pix || lenFrame != sibling(2, false).pix {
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
