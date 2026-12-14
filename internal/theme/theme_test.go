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
