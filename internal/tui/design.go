package tui

import (
	"fmt"
	"image/color"
	"os"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/theme"
	"github.com/golune/agentic/internal/tui/list"
)

const transitionSeconds = .16

func (m *Model) matte() bool         { return m.cfg.Config().Theme == theme.Matte }
func (m *Model) raised() color.Color { return blend(m.colors.Surface, m.colors.Selected, .4) }
func asciiBrand() bool               { return os.Getenv("TERM") == "dumb" || os.Getenv("AGENTIC_ASCII") == "1" }
func (m *Model) brand(width int) string {
	mark := "╭─●─╮"
	if asciiBrand() {
		mark = `/|\`
	}
	if width < 13 {
		return mark
	}
	return mark + " Agentic"
}
func (m *Model) signature() []string {
	if asciiBrand() {
		return []string{"  o", ` /|\   A G E N T I C`, "o o o"}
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

// Show context separately from controls. Keep the same number of rows while
// typing a filter so that the selected item never shifts under the pointer.
func (m *Model) overview(d *dialog) string {
	if m.height < 14 || m.width < 56 || d.items == nil || d.review != "" {
		return ""
	}
	switch d.name {
	case "manage", "sessions", "switch", "processes":
		return fmt.Sprintf("%d sessions   ·   %d rooms   ·   %d detected integrations", len(m.Sessions), len(m.Rooms), m.installed)
	case "settings":
		c := m.cfg.Config()
		motion := c.Animations
		if c.ReducedMotion {
			motion = "reduced"
		}
		return fmt.Sprintf("%s   ·   %s motion   ·   %d composer rows", c.Theme, motion, c.ComposerRows)
	case "agentList", "new":
		return fmt.Sprintf("%d detected integrations   ·   %d launch modes", m.installed, len(m.agents))
	case "members", "ask", "add":
		if r := m.selectedRoom(); r != nil {
			return fmt.Sprintf("%s   ·   %d active   ·   %d queued", r.Policy.Mode, len(r.Running), len(r.Pending))
		}
	case "model":
		if s := m.current(); s != nil && s.Model != "" {
			return "Current model   " + s.Model
		}
	case "utility", "utilitySettings":
		c := m.cfg.Config().Utility
		if c.Auto {
			return "Automatic selection   ·   verified free models"
		}
		return "Selected   " + c.Provider + " / " + c.Model
	case "resources":
		return "Process samples   ·   select a row to open its session"
	}
	return ""
}
func (m *Model) panelAccent(i int) color.Color {
	if !m.matte() {
		return m.glow(float64(i) * .45)
	}
	if !m.reacting() {
		return m.colors.Border
	}
	return blend(m.colors.Muted, m.colors.Border, theme.Ease((m.motion.t-m.motion.effects.last.at)/transitionSeconds))
}
