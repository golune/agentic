package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
)

// Source coordinates are offsets into the visible, unwrapped message, never
// into ANSI sequences or the terminal grid. Headers have no selectable bytes.
type chatBlock struct {
	id      uint64
	text    string
	lines   []string
	rows    []sourceRow
	toggle  bool
	toolKey string
	links   []linkSpan
}
type sourceRow struct {
	block       int
	lo, hi, pad int
	header      bool
}

func (b *chatBlock) addLine(render string, row sourceRow) {
	b.lines = append(b.lines, render)
	b.rows = append(b.rows, row)
}

func codeLines(raw string) []string {
	var lines []string
	fence := ""
	for line := range strings.SplitSeq(raw, "\n") {
		trim := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(trim, fence) {
				fence = ""
			} else {
				lines = append(lines, line)
			}
		} else if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			fence = trim[:3]
		}
	}
	return lines
}

// Glamour handles styles before wrapping. Strip only renderer margins, keeping
// source indentation (including tabs) and explicit newlines in the copy buffer.
func (b *chatBlock) body(text, raw string, width int, markdown bool) {
	var code []string
	if markdown {
		code = codeLines(raw)
	}
	var source strings.Builder
	if markdown && strings.Contains(text, "\n") {
		// Glamour adds spacer lines around block elements, including fenced code.
		lines := strings.Split(text, "\n")
		for len(lines) > 0 && strings.TrimSpace(ansi.Strip(lines[0])) == "" {
			lines = lines[1:]
		}
		for len(lines) > 0 && strings.TrimSpace(ansi.Strip(lines[len(lines)-1])) == "" {
			lines = lines[:len(lines)-1]
		}
		text = strings.Join(lines, "\n")
	}
	for line := range strings.SplitSeq(text, "\n") {
		plain := ansi.Strip(line)
		pad := 0
		literal := false
		if markdown {
			if len(code) > 0 && plain == "    "+code[0] {
				pad = 4
				literal = true
				code = code[1:]
			} else if strings.HasPrefix(plain, "  ") {
				pad = 2
				if strings.HasPrefix(plain, "   ") && strings.HasSuffix(plain, " ") && strings.Contains(raw, "# "+strings.TrimSpace(plain)) {
					pad = 3
					plain = strings.TrimSuffix(plain, " ")
				}
			}
			if pad > 0 {
				line = ansi.Cut(line, pad, ansi.StringWidth(plain))
				plain = plain[pad:]
			}
		}
		if len(b.rows) > 1 {
			source.WriteByte('\n')
		}
		start := source.Len()
		source.WriteString(plain)
		pad = min(pad, max(0, width-2))
		avail := max(1, width-pad)
		tab := strings.Repeat(" ", min(avail, 4))
		if markdown && !literal && !strings.Contains(plain, "\t") && !strings.HasPrefix(plain, " ") {
			line = ansi.Wordwrap(line, avail, "")
		}
		if strings.Contains(plain, "\t") {
			// A tab is a single logical character even when expanded into several cells.
			// Wrap between graphemes so a tab never straddles rows.
			var row strings.Builder
			x, offset := 0, 0
			g := uniseg.NewGraphemes(plain)
			for g.Next() {
				low, _ := g.Positions()
				token := g.Str()
				if token == "\t" {
					token = tab
				}
				w := ansi.StringWidth(token)
				if x > 0 && x+w > avail {
					b.addLine(strings.Repeat(" ", pad)+row.String(), sourceRow{lo: start + offset, hi: start + low, pad: pad})
					row.Reset()
					x = 0
					offset = low
				}
				row.WriteString(token)
				x += w
			}
			b.addLine(strings.Repeat(" ", pad)+row.String(), sourceRow{lo: start + offset, hi: start + len(plain), pad: pad})
			continue
		}
		offset := 0
		for part := range strings.SplitSeq(ansi.Hardwrap(line, avail, true), "\n") {
			visible := ansi.Strip(part)
			// Word wrapping can omit the separator at a soft break.
			if gap := strings.Index(plain[offset:], visible); gap > 0 {
				offset += gap
			}
			end := min(len(plain), offset+len(visible))
			b.addLine(strings.Repeat(" ", pad)+part, sourceRow{lo: start + offset, hi: start + end, pad: pad})
			offset = end
		}
	}
	b.text = source.String()
}
