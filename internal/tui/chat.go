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
			if (msg.Role == "Codex" || msg.Role == "Assistant") && c.renderer != nil {
				if s, err := c.renderer.Render(text); err == nil {
					text = strings.Trim(s, "\n")
				}
			}
			head := bold(m.colors.Primary, msg.Role)
			if msg.Role == "You" {
				head = bold(m.colors.Accent, msg.Role)
			}
			c.blocks = append(c.blocks, strings.Split(head+"\n"+ansi.Hardwrap(text, r.Dx(), true)+"\n", "\n"))
		}
		c.lines = nil
		for _, block := range c.blocks {
			c.lines = append(c.lines, block...)
		}
		c.messages = m.Messages
	}
	end := max(0, len(c.lines)-m.scroll)
	draw(scr, r, strings.Join(c.lines[max(0, end-r.Dy()):end], "\n"))
}
