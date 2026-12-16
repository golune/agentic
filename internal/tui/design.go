package tui

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/theme"
	"github.com/golune/agentic/internal/tui/list"
	"image/color"
	"os"
	"strings"
)

const transitionSeconds = .16

func (m *Model) matte() bool         { return m.cfg.Config().Theme == theme.Matte }
func (m *Model) raised() color.Color { return blend(m.colors.Surface, m.colors.Selected, .4) }
func asciiBrand() bool               { return os.Getenv("TERM") == "dumb" || os.Getenv("AGENTIC_ASCII") == "1" }
func (m *Model) brand(width int) string {
	mark := "╭┬╮"
	if asciiBrand() {
		mark = "/|" + string(rune(92))
	}
	if width < 11 {
		return mark
	}
	return mark + " Agentic"
}
func (m *Model) signature() []string {
	if asciiBrand() {
		return []string{"  o", " /|" + string(rune(92)) + "   A G E N T I C", "o o o"}
	}
	return []string{"  ●", "╭─┼─╮  A G E N T I C", "● ● ●"}
}

// Section headings reserve the right edge for the filtered result count.
func (m *Model) section(title string, width int, items *list.FilterableList) string {
	label := clean(title)
	if items == nil || width < 30 {
		return m.styled(theme.ComponentDialog, m.colors.Primary, true, label)
	}
	count := fmt.Sprint(items.Len())
	label = ansi.Truncate(label, width-len(count)-2, "…")
	return m.styled(theme.ComponentDialog, m.colors.Primary, true, label) + strings.Repeat(" ", width-ansi.StringWidth(label)-len(count)) + paint(m.colors.Muted, count)
}
