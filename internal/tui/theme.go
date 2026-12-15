package tui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	glamouransi "charm.land/glamour/v2/ansi"
	"charm.land/glamour/v2/styles"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/kilocode/agentic/internal/theme"
	"github.com/rivo/uniseg"
)

// applyComponent returns a lipgloss style for a component. A user override
// replaces the component's default attributes; unspecified colors keep the
// semantic fallback supplied by the caller.
func (m *Model) applyComponent(comp theme.Component, fallbackFG color.Color, fallbackBold bool) lipgloss.Style {
	s := m.styles[comp]
	style := lipgloss.NewStyle()
	if s.Set {
		fg := fallbackFG
		if s.Fg != nil {
			fg = s.Fg
		}
		if fg != nil {
			style = style.Foreground(fg)
		}
		if s.Bg != nil {
			style = style.Background(s.Bg)
		}
		if s.Bold {
			style = style.Bold(true)
		}
		if s.Italic {
			style = style.Italic(true)
		}
		if s.Underline {
			style = style.Underline(true)
		}
		if s.Faint {
			style = style.Faint(true)
		}
		return style
	}
	if fallbackFG != nil {
		style = style.Foreground(fallbackFG)
	}
	if fallbackBold {
		style = style.Bold(true)
	}
	return style
}

func (m *Model) styled(comp theme.Component, fallbackFG color.Color, fallbackBold bool, text string) string {
	if text == "" {
		return ""
	}
	return m.applyComponent(comp, fallbackFG, fallbackBold).Render(text)
}

func (m *Model) compFG(comp theme.Component, fallback color.Color) color.Color {
	if s := m.styles[comp]; s.Set && s.Fg != nil {
		return s.Fg
	}
	return fallback
}

func (m *Model) compBG(comp theme.Component, fallback color.Color) color.Color {
	if s := m.styles[comp]; s.Set && s.Bg != nil {
		return s.Bg
	}
	return fallback
}

func (m *Model) compBold(comp theme.Component, fallback bool) bool {
	if s := m.styles[comp]; s.Set {
		return s.Bold
	}
	return fallback
}

func (m *Model) selectionStyle() lipgloss.Style {
	style := lipgloss.NewStyle()
	if s := m.styles[theme.ComponentSelected]; s.Set {
		fg := s.Fg
		if fg == nil {
			fg = m.colors.Primary
		}
		style = style.Foreground(fg)
		if s.Bg != nil {
			style = style.Background(s.Bg)
		}
		if s.Bold {
			style = style.Bold(true)
		}
		if s.Italic {
			style = style.Italic(true)
		}
		if s.Underline {
			style = style.Underline(true)
		}
		return style
	}
	return style.Background(m.colors.Selected).Foreground(m.colors.Primary).Bold(true)
}

func (m *Model) textInputStyles() textinput.Styles {
	c := m.colors
	state := textinput.StyleState{
		Text:        m.applyComponent(theme.ComponentEditor, c.FG, false),
		Prompt:      m.applyComponent(theme.ComponentComposer, c.Primary, true),
		Placeholder: m.applyComponent(theme.ComponentMuted, c.Muted, false),
		Suggestion:  m.applyComponent(theme.ComponentMuted, c.Muted, false),
	}
	return textinput.Styles{Focused: state, Blurred: state, Cursor: textinput.CursorStyle{Color: m.compFG(theme.ComponentEditor, c.Accent), Shape: tea.CursorBlock}}
}

const terminalColorPollInterval = 2 * time.Second

// terminalColorPollMsg schedules the next terminal colorscheme query while the
// System theme stays active.
type terminalColorPollMsg struct{}

func (m *Model) systemThemeActive() bool {
	return m.cfg.Config().Theme == theme.System
}

// pollTerminalColors requests the terminal's current background, foreground
// and cursor colors (OSC 11/10/12) and keeps polling while System is selected.
// Bubble Tea turns the replies into BackgroundColorMsg, ForegroundColorMsg and
// CursorColorMsg.
func (m *Model) pollTerminalColors() tea.Cmd {
	if !m.systemThemeActive() {
		m.colorPolling = false
		return nil
	}
	m.colorPolling = true
	return tea.Batch(
		tea.RequestBackgroundColor,
		tea.RequestForegroundColor,
		tea.RequestCursorColor,
		tea.Tick(terminalColorPollInterval, func(time.Time) tea.Msg { return terminalColorPollMsg{} }),
	)
}

// applyTerminalScheme stores the latest polled colors and rebuilds the
// System theme immediately when it is active.
func (m *Model) applyTerminalScheme() {
	theme.SetTerminalScheme(m.terminalScheme)
	if m.systemThemeActive() {
		m.theme()
	}
}

func hexColor(c color.Color) string {
	if c == nil {
		return ""
	}
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}

func colorPtr(c color.Color) *string {
	s := hexColor(c)
	return &s
}

func boolPtr(v bool) *bool { return &v }

// markdownStyle maps the semantic palette onto glamour's Markdown renderer so
// fenced code, headings, links and emphasis also follow user themes.
func (m *Model) markdownStyle() glamouransi.StyleConfig {
	cfg := styles.DarkStyleConfig
	if m.light {
		cfg = styles.LightStyleConfig
	}
	c := m.colors
	chatFG := m.compFG(theme.ComponentChat, c.FG)
	chatBG := m.compBG(theme.ComponentChat, c.BG)
	cfg.Document.Color = colorPtr(chatFG)
	cfg.Document.BackgroundColor = colorPtr(chatBG)
	cfg.Heading.Color = colorPtr(m.compFG(theme.ComponentHeader, c.Primary))
	cfg.Heading.Bold = boolPtr(true)
	cfg.H1.Color = colorPtr(c.BG)
	cfg.H1.BackgroundColor = colorPtr(c.Primary)
	cfg.H1.Bold = boolPtr(true)
	cfg.H2.Color = colorPtr(c.Primary)
	cfg.H3.Color = colorPtr(c.Accent)
	cfg.H4.Color = colorPtr(c.Accent)
	cfg.H5.Color = colorPtr(c.Muted)
	cfg.H6.Color = colorPtr(c.Muted)
	cfg.HorizontalRule.Color = colorPtr(c.Border)
	cfg.Emph.Color = colorPtr(c.Accent)
	cfg.Emph.Italic = boolPtr(true)
	cfg.Strong.Color = colorPtr(chatFG)
	cfg.Strong.Bold = boolPtr(true)
	cfg.Code.Color = colorPtr(c.Accent)
	cfg.Code.BackgroundColor = colorPtr(c.Surface)
	cfg.CodeBlock.Color = colorPtr(chatFG)
	cfg.CodeBlock.BackgroundColor = colorPtr(c.Surface)
	cfg.Link.Color = colorPtr(c.Accent)
	cfg.Link.Underline = boolPtr(true)
	cfg.LinkText.Color = colorPtr(c.Accent)
	cfg.BlockQuote.Color = colorPtr(c.Muted)
	cfg.Item.Color = colorPtr(c.Primary)
	cfg.Enumeration.Color = colorPtr(c.Primary)
	if m.light {
		cfg.CodeBlock.Theme = "github"
	} else {
		cfg.CodeBlock.Theme = "dracula"
	}
	return cfg
}

func gradientAt(colors []color.Color, pos float64) color.Color {
	if len(colors) == 0 {
		return nil
	}
	if len(colors) == 1 {
		return colors[0]
	}
	pos = math.Mod(pos, 1)
	if pos < 0 {
		pos += 1
	}
	scaled := pos * float64(len(colors)-1)
	i := min(len(colors)-2, int(scaled))
	return blend(colors[i], colors[i+1], scaled-float64(i))
}

// gradientText colors plain text across a palette gradient. colorCycle shifts
// the gradient over time; frames artwork uses this for its living neon look.
func (m *Model) gradientText(text string, colors []color.Color, phase float64, colorCycle bool) string {
	if text == "" {
		return ""
	}
	if len(colors) == 0 {
		c := m.glow(0)
		colors = []color.Color{c, m.glow(math.Pi)}
	}
	total := max(1, ansi.StringWidth(text))
	var b strings.Builder
	x := 0
	g := uniseg.NewGraphemes(text)
	for g.Next() {
		s := g.Str()
		w := max(1, g.Width())
		if s == " " {
			b.WriteString(" ")
		} else {
			pos := float64(x) / float64(total)
			if len(colors) > 2 || colorCycle {
				if colorCycle {
					pos = math.Mod(pos+phase, 1)
				}
			}
			c := gradientAt(colors, pos)
			b.WriteString(lipgloss.NewStyle().Foreground(c).Render(s))
		}
		x += w
	}
	return b.String()
}
