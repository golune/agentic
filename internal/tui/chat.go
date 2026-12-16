package tui

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/glamour/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/golune/agentic/internal/acptrace"
	"github.com/golune/agentic/internal/session"
	"github.com/golune/agentic/internal/theme"
)

// As in Crush common/markdown.go and chat/assistant.go, keep the renderer
// and stable prefix across deltas. Only structured messages are Markdown.
type chatCache struct {
	dirty    bool
	width    int
	renderer *glamour.TermRenderer
	messages []session.Message
	blocks   []chatBlock
	rows     []sourceRow
	lines    []string
}

func accent(hex string, fallback color.Color) color.Color {
	if n, err := strconv.ParseUint(hex, 16, 24); err == nil {
		return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
	}
	return fallback
}
func (m *Model) drawChat(scr uv.Screen, r image.Rectangle) {
	c := &m.chat
	if c.width != r.Dx() {
		*c = chatCache{width: r.Dx()}
	}
	if c.dirty || !slices.Equal(m.Messages, c.messages) {
		if c.dirty {
			c.messages = nil
			c.dirty = false
		}
		n := 0
		for n < min(len(c.messages), len(m.Messages)) && m.Messages[n] == c.messages[n] {
			n++
		}
		clear(c.blocks[n:])
		c.blocks = c.blocks[:n]
		for _, msg := range m.Messages[n:] {
			id := msg.ID
			if id == 0 {
				id = uint64(len(c.blocks) + 1)
			}
			block := chatBlock{id: id}
			raw := strings.ReplaceAll(ansi.Strip(msg.Text), "\r\n", "\n")
			text := raw
			markdown := false
			failed := msg.Role == "Attention" || msg.Role == "Error" || toolFailed(msg)
			if m.folded[m.Active][msg.Cycle] && msg.Role != "You" && !failed {
				c.blocks = append(c.blocks, block)
				continue
			}
			if isToolCall(msg) {
				block.toggle = true
				key := m.Active + "\x00" + messageToolKey(msg)
				block.toolKey = key
				m.renderToolCall(&block, msg, m.toolOpen(key), r.Dx())
				if acptrace.Enabled() {
					acptrace.Log(fmt.Sprintf(
						"seq=0 layer=tui action=render subsystem=chat.block entry=%d agent=%q session=%q call=%q status=%q input_len=%d output_len=%d",
						msg.ID, msg.ToolOwner, msg.ToolSession, msg.ToolCallID, msg.ToolStatus, len(msg.ToolInput), len(msg.ToolOutput),
					))
				}
				if !m.cfg.Config().Compact {
					block.addLine("", sourceRow{header: true})
				}
				c.blocks = append(c.blocks, block)
				continue
			}
			if msg.Role == "Assistant" && !m.cfg.Config().PlainText {
				// A single plain paragraph needs wrapping only. Switch to the
				// Markdown renderer as soon as a formatting construct arrives.
				if !strings.ContainsAny(text, "\n\t#[]*~_`<>|\\-&!") && !strings.HasPrefix(text, "    ") {
					markdown = true
					text = "  " + strings.ReplaceAll(text, "\n", "\n  ")
				} else {
					if c.renderer == nil {
						c.renderer, _ = glamour.NewTermRenderer(glamour.WithStyles(m.markdownStyle()), glamour.WithWordWrap(0), glamour.WithPreservedNewLines())
					}
					if c.renderer != nil {
						if s, err := c.renderer.Render(text); err == nil {
							markdown = true
							text = strings.Trim(s, "\n")
						}
					}
				}
			}
			head := m.styled(theme.ComponentAssistant, m.colors.Primary, true, "◆ "+msg.Role)
			if msg.Speaker != "" {
				name, detail, _ := strings.Cut(clean(msg.Speaker), " · ")
				tone := 0
				for _, ch := range name {
					tone = (tone*31 + int(ch)) % 13
				}
				icon := msg.Avatar
				if icon == "" {
					icon = "◆"
				}
				head = m.styled(theme.ComponentAssistant, accent(msg.Color, blend(m.colors.Primary, m.colors.Accent, float64(tone)/12)), true, icon+" "+name) + m.styled(theme.ComponentMuted, m.colors.Muted, false, "  "+detail)
			}
			switch msg.Role {
			case "Decision":
				head = m.styled(theme.ComponentDecision, m.colors.Accent, true, "◈ "+clean(text))
				text = ""
			case "Transfer":
				head = m.styled(theme.ComponentSuccess, m.colors.Success, false, clean(text))
				text = ""
			case "Room":
				head = m.styled(theme.ComponentMuted, m.colors.Muted, false, "◇ "+clean(text))
				text = ""
			case "You":
				head = m.styled(theme.ComponentUser, m.colors.Accent, true, "❯ You")
				if m.folded[m.Active][msg.Cycle] {
					head += "  ▸ folded"
				}
			case "Tool", "Output", "Command":
				block.toggle = true
				marker := "▾ "
				if !m.expanded[m.Active] {
					marker = "▸ "
					text = ansi.Truncate(clean(text), r.Dx()-1, "…")
				}
				head = m.styled(theme.ComponentTool, m.colors.Info, true, marker+msg.Role) + m.styled(theme.ComponentMuted, m.colors.Muted, false, "  F6")
			case "Reasoning":
				block.toggle = true
				head = m.styled(theme.ComponentReasoning, m.colors.Muted, false, "◌ Reasoning · F6")
				if !m.expanded[m.Active] {
					text = ""
				}
			case "Attention":
				head = m.styled(theme.ComponentWarning, m.colors.Warning, true, "! Attention")
			case "Error":
				head = m.styled(theme.ComponentError, m.colors.Error, true, "! Error")
			case "Result":
				head = m.styled(theme.ComponentSuccess, m.colors.Success, false, "↳ Result")
			}
			if msg.Speaker != "" && msg.Role != "Assistant" {
				head += "  " + m.styled(theme.ComponentMuted, m.colors.Muted, false, clean(msg.Speaker))
			}
			block.addLine(m.eventHeader(msg, head, r.Dx()), sourceRow{header: true})
			if text != "" {
				block.body(text, raw, r.Dx(), markdown)
				// Closing Markdown delimiters can retroactively restyle a streamed
				// prefix. Keep the selected logical bytes until the selection clears.
				if markdown && (m.sel.drag || m.sel.valid) {
					for _, a := range []anchor{m.sel.start, m.sel.end} {
						if a.id == id && strings.HasPrefix(msg.Text, a.source) && !strings.HasPrefix(block.text, a.visible) {
							pinned := a.visible + ansi.Strip(msg.Text[len(a.source):])
							block.lines = block.lines[:1]
							block.rows = block.rows[:1]
							block.body(pinned, pinned, r.Dx(), false)
							m.sel.pinned = true
							break
						}
					}
				}
				block.findLinks()
			}
			if !m.cfg.Config().Compact {
				block.addLine("", sourceRow{header: true})
			}
			c.blocks = append(c.blocks, block)
		}
		oldHeight := len(c.lines)
		clear(c.lines)
		c.lines = c.lines[:0]
		c.rows = c.rows[:0]
		for i, block := range c.blocks {
			c.lines = append(c.lines, block.lines...)
			for _, row := range block.rows {
				row.block = i
				c.rows = append(c.rows, row)
			}
		}
		if (m.scroll > 0 || m.sel.drag || m.sel.valid) && oldHeight > 0 {
			m.scroll += max(0, len(c.lines)-max(oldHeight, r.Dy()))
		}
		c.messages = m.Messages
	}
	m.scroll = min(m.scroll, max(0, len(c.lines)-r.Dy()))
	end := len(c.lines) - m.scroll
	start := max(0, end-r.Dy())
	draw(scr, r, strings.Join(c.lines[start:end], "\n"))
	for i := start; i < end; i++ {
		idx := c.rows[i].block
		if c.lines[i] == "" {
			continue
		}
		y := r.Min.Y + i - start
		switch c.messages[idx].Role {
		case "Command", "Tool", "Output", "Result", "Error", "You":
			bg := m.colors.Surface
			if c.rows[i].header {
				bg = m.raised()
			}
			tint(scr, image.Rect(r.Min.X, y, r.Max.X, y+1), bg, m.colors.FG)
		}
	}
	m.highlight(scr, r, start, end)
}

func toolFailed(msg session.Message) bool {
	return strings.EqualFold(msg.ToolStatus, "failed") || msg.ToolError != "" || msg.ToolHasExit && msg.ToolExitCode != 0
}

func (m *Model) eventHeader(msg session.Message, title string, width int) string {
	stamp := msg.CreatedMs
	if msg.ToolStartedMs > 0 {
		stamp = msg.ToolStartedMs
	}
	if stamp <= 0 || width < 21 {
		return ansi.Truncate(title, max(1, width), "…")
	}
	clock := time.UnixMilli(stamp).Format("15:04:05")
	return m.styled(theme.ComponentMuted, m.colors.Muted, false, clock+"  ") + ansi.Truncate(title, width-10, "…")
}
