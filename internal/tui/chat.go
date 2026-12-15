package tui

import (
	"image"
	"slices"
	"strings"

	"charm.land/glamour/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/kilocode/agentic/internal/config"
	"github.com/kilocode/agentic/internal/session"
)

// As in Crush common/markdown.go and chat/assistant.go, keep the renderer
// and stable prefix across deltas. Only structured messages are Markdown.
type chatCache struct {
	width    int
	renderer *glamour.TermRenderer
	messages []session.Message
	blocks   [][]string
	lines    []string
}

func (m *Model) drawChat(scr uv.Screen, r image.Rectangle) {
	c := &m.chat
	if c.width != r.Dx() {
		theme := "dark"
		if m.cfg.Config().Theme == config.ThemeLight {
			theme = "light"
		}
		renderer, _ := glamour.NewTermRenderer(glamour.WithStandardStyle(theme), glamour.WithWordWrap(r.Dx()))
		*c = chatCache{width: r.Dx(), renderer: renderer}
	}
	if !slices.Equal(m.Messages, c.messages) {
		n := 0
		for n < min(len(c.messages), len(m.Messages)) && m.Messages[n] == c.messages[n] {
			n++
		}
		c.blocks = c.blocks[:n]
		for _, msg := range m.Messages[n:] {
			text := ansi.Strip(msg.Text)
			if msg.Role == "Assistant" && !m.cfg.Config().PlainText && c.renderer != nil {
				if s, err := c.renderer.Render(text); err == nil {
					text = strings.Trim(s, "\n")
				}
			}
			head := bold(m.colors.Primary, "◆ "+msg.Role)
			if msg.Speaker != "" {
				name, detail, _ := strings.Cut(clean(msg.Speaker), " · ")
				tone := 0
				for _, ch := range name {
					tone = (tone*31 + int(ch)) % 13
				}
				head = bold(blend(m.colors.Primary, m.colors.Accent, float64(tone)/12), "◆ "+name) + paint(m.colors.Muted, "  "+detail)
			}
			switch msg.Role {
			case "Room":
				head = paint(m.colors.Muted, "◇ "+clean(text))
				text = ""
			case "You":
				head = bold(m.colors.Accent, "❯ You")
			case "Tool", "Output", "Command":
				marker := "▾ "
				if !m.expanded[m.Active] {
					marker = "▸ "
					text = ansi.Truncate(clean(text), r.Dx()-1, "…")
				}
				head = bold(m.colors.Success, marker+msg.Role) + paint(m.colors.Muted, "  F6")
			case "Reasoning":
				head = paint(m.colors.Muted, "◌ Reasoning")
				text = ""
			case "Error":
				head = bold(m.colors.Warning, "! Error")
			case "Result":
				head = paint(m.colors.Success, "↳ Result")
			}
			if msg.Speaker != "" && msg.Role != "Assistant" {
				head += "  " + paint(m.colors.Muted, clean(msg.Speaker))
			}
			block := ansi.Truncate(head, r.Dx(), "…") + "\n"
			if text != "" {
				block += ansi.Hardwrap(text, r.Dx(), true) + "\n"
			}
			c.blocks = append(c.blocks, strings.Split(block, "\n"))
		}
		oldHeight := len(c.lines)
		c.lines = nil
		for _, block := range c.blocks {
			c.lines = append(c.lines, block...)
		}
		if m.scroll > 0 && oldHeight > 0 {
			m.scroll += max(0, len(c.lines)-oldHeight)
		}
		c.messages = m.Messages
	}
	m.scroll = min(m.scroll, max(0, len(c.lines)-r.Dy()))
	end := len(c.lines) - m.scroll
	draw(scr, r, strings.Join(c.lines[max(0, end-r.Dy()):end], "\n"))
}
