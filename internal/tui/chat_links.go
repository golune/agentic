package tui

import (
	"image"
	"net/url"
	"regexp"
	"strings"

	uv "github.com/charmbracelet/ultraviolet"
)

var visibleURL = regexp.MustCompile("https?://[^[:space:][:cntrl:]<>\"\x60]+")

type linkSpan struct {
	start, end int
	link       uv.Link
}

// Only link visible HTTP(S) addresses. The terminal owns link activation;
// selection never launches a browser or executes a URL.
func (b *chatBlock) findLinks() {
	for _, pair := range visibleURL.FindAllStringIndex(b.text, 128) {
		raw := strings.TrimRight(b.text[pair[0]:pair[1]], ".,;!?")
		if len(raw) > 2048 {
			continue
		}
		if strings.HasSuffix(raw, ")") && strings.Count(raw, ")") > strings.Count(raw, "(") {
			raw = strings.TrimSuffix(raw, ")")
		}
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || u.User != nil {
			continue
		}
		b.links = append(b.links, linkSpan{pair[0], pair[0] + len(raw), uv.NewLink(u.String())})
	}
}
func (m *Model) linkChat(scr uv.Screen) {
	if m.Active == "" || m.native() || m.motion.intro || m.sel.drag {
		return
	}
	area := m.chatArea()
	first := m.topRow()
	for n := first; n < min(len(m.chat.rows), first+area.Dy()); n++ {
		row := m.chat.rows[n]
		links := m.chat.blocks[row.block].links
		if row.header || len(links) == 0 {
			continue
		}
		for _, span := range links {
			if span.end <= row.lo || span.start >= row.hi {
				continue
			}
			m.cells(row, func(lo, hi, x, w int) bool {
				pt := image.Pt(area.Min.X+x, area.Min.Y+n-first)
				if lo >= span.start && hi <= span.end && pt.In(area) && !pt.In(m.layout.menu) {
					if cell := scr.CellAt(pt.X, pt.Y); cell != nil {
						cell.Link = span.link
					}
				}
				return hi < span.end
			})
		}
	}
}
