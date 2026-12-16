package tui

import (
	"fmt"
	"html"
	"image/color"
	"os"
	"strings"
	"testing"

	uv "github.com/charmbracelet/ultraviolet"
)

// Capture the actual foreground, background and glyph runs of the frame.
// Keep fixtures independent of installed fonts and real user directories.
func captureSVG(t *testing.T, m *Model, name string) {
	t.Helper()
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" font-family="DejaVu Sans Mono,monospace" font-size="15" xml:space="preserve">`+"\n", 10*m.width, 21*m.height)
	hex := func(c color.Color) string {
		if c == nil {
			return "#e8e8e8"
		}
		r, g, b, _ := c.RGBA()
		return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
	}
	for y, line := range m.renderer.last.Lines {
		for x := 0; x < len(line); {
			end := x + 1
			for end < len(line) && line[end].Style.Bg == line[x].Style.Bg {
				end++
			}
			fmt.Fprintf(&svg, `<rect x="%d" y="%d" width="%d" height="21" fill="%s"/>`+"\n", 10*x, 21*y, 10*(end-x), hex(line[x].Style.Bg))
			x = end
		}
		for x := 0; x < len(line); {
			if line[x].Content == " " || line[x].Width == 0 {
				x++
				continue
			}
			end := x + 1
			var run strings.Builder
			run.WriteString(line[x].Content)
			for end < len(line) && line[end].Style.Fg == line[x].Style.Fg && line[end].Style.Attrs == line[x].Style.Attrs && line[end].Content != " " {
				run.WriteString(line[end].Content)
				end++
			}
			if text := strings.TrimSpace(run.String()); text != "" {
				weight := ""
				if line[x].Style.Attrs&uv.AttrBold != 0 {
					weight = ` font-weight="bold"`
				}
				fmt.Fprintf(&svg, `<text x="%d" y="%d" fill="%s"%s>%s</text>`+"\n", 10*x, 21*y+16, hex(line[x].Style.Fg), weight, html.EscapeString(text))
			}
			x = end
		}
	}
	svg.WriteString("</svg>\n")
	if err := os.WriteFile("../../docs/frames/"+name+".svg", []byte(svg.String()), 0644); err != nil {
		t.Fatal(err)
	}
}
