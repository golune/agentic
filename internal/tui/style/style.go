// Package style implements Agentic's token-based design system, adapted
// from Crush's visual language. Colors are derived from a small palette of
// design tokens so themes can be swapped without touching component code.
package style

import (
	"charm.land/lipgloss/v2"
)

// Token is a named design token used throughout the UI.
type Token string

const (
	TokenBg          Token = "bg"
	TokenBgSurface   Token = "bg_surface"
	TokenFg          Token = "fg"
	TokenFgMuted     Token = "fg_muted"
	TokenPrimary     Token = "primary"
	TokenSecondary   Token = "secondary"
	TokenSuccess     Token = "success"
	TokenWarning     Token = "warning"
	TokenError       Token = "error"
	TokenBorder      Token = "border"
	TokenBorderFocus Token = "border_focus"
	TokenAccent      Token = "accent"
	TokenSidebar     Token = "sidebar"
	TokenSidebarItem Token = "sidebar_item"
	TokenSelected    Token = "selected"
	TokenMutedBorder Token = "muted_border"
)

// Palette maps tokens to colors.
type Palette map[Token]string

// resolve returns the lipgloss color for a token, falling back to the
// token's default if missing.
func (p Palette) resolve(t Token) string {
	if c, ok := p[t]; ok && c != "" {
		return c
	}
	return defaults[t]
}

var defaults = map[Token]string{
	TokenBg:          "#111111",
	TokenBgSurface:   "#1a1a1a",
	TokenFg:          "#eaeaea",
	TokenFgMuted:     "#8a8a8a",
	TokenPrimary:     "#58a6ff",
	TokenSecondary:   "#8b949e",
	TokenSuccess:     "#3fb950",
	TokenWarning:     "#d29922",
	TokenError:       "#f85149",
	TokenBorder:      "#30363d",
	TokenBorderFocus: "#58a6ff",
	TokenAccent:      "#a5a5ff",
	TokenSidebar:     "#0d0d0d",
	TokenSidebarItem: "#161616",
	TokenSelected:    "#264653",
	TokenMutedBorder: "#21262d",
}

// Dark is the default Crush-inspired dark palette.
var Dark = Palette{
	TokenBg:          "#0f0f0f",
	TokenBgSurface:   "#161616",
	TokenFg:          "#eaeaea",
	TokenFgMuted:     "#8a8a8a",
	TokenPrimary:     "#58a6ff",
	TokenSecondary:   "#8b949e",
	TokenSuccess:     "#3fb950",
	TokenWarning:     "#d29922",
	TokenError:       "#f85149",
	TokenBorder:      "#30363d",
	TokenBorderFocus: "#58a6ff",
	TokenAccent:      "#a5a5ff",
	TokenSidebar:     "#0d0d0d",
	TokenSidebarItem: "#161616",
	TokenSelected:    "#1f3a5f",
	TokenMutedBorder: "#21262d",
}

// Light is a light theme variant.
var Light = Palette{
	TokenBg:          "#f5f5f5",
	TokenBgSurface:   "#ffffff",
	TokenFg:          "#1a1a1a",
	TokenFgMuted:     "#666666",
	TokenPrimary:     "#0066cc",
	TokenSecondary:   "#555555",
	TokenSuccess:     "#007a33",
	TokenWarning:     "#b8860b",
	TokenError:       "#cc0000",
	TokenBorder:      "#cccccc",
	TokenBorderFocus: "#0066cc",
	TokenAccent:      "#5555ff",
	TokenSidebar:     "#eeeeee",
	TokenSidebarItem: "#ffffff",
	TokenSelected:    "#cce6ff",
	TokenMutedBorder: "#dddddd",
}

// Charm is a Charmtone-inspired palette.
var Charm = Palette{
	TokenBg:          "#0b0c0f",
	TokenBgSurface:   "#111318",
	TokenFg:          "#e6e6e6",
	TokenFgMuted:     "#7a7a7a",
	TokenPrimary:     "#7da6ff",
	TokenSecondary:   "#9aa5b1",
	TokenSuccess:     "#6ee38e",
	TokenWarning:     "#e9c063",
	TokenError:       "#ff5f7e",
	TokenBorder:      "#2d3038",
	TokenBorderFocus: "#7da6ff",
	TokenAccent:      "#c48cff",
	TokenSidebar:     "#0a0b0d",
	TokenSidebarItem: "#0f1115",
	TokenSelected:    "#242b3a",
	TokenMutedBorder: "#1c1f26",
}

// All returns every named palette.
var All = map[string]Palette{"dark": Dark, "light": Light, "charm": Charm}

// Styles holds derived lipgloss styles built from a palette.
type Styles struct {
	Base          lipgloss.Style
	Sidebar       lipgloss.Style
	SidebarItem   lipgloss.Style
	SidebarActive lipgloss.Style
	Selected      lipgloss.Style
	Main          lipgloss.Style
	Panel         lipgloss.Style
	Border        lipgloss.Style
	BorderFocus   lipgloss.Style
	Header        lipgloss.Style
	Footer        lipgloss.Style
	Muted         lipgloss.Style
	Success       lipgloss.Style
	Warning       lipgloss.Style
	Error         lipgloss.Style
	Primary       lipgloss.Style
	Accent        lipgloss.Style
	Composer      lipgloss.Style
	ComposerFocus lipgloss.Style
	OutputLine    lipgloss.Style
	Dialog        lipgloss.Style
	DialogTitle   lipgloss.Style
	Help          lipgloss.Style
}

// NewStyles builds Styles from a palette.
func NewStyles(p Palette) *Styles {
	bg := lipgloss.Color(p.resolve(TokenBg))
	surface := lipgloss.Color(p.resolve(TokenBgSurface))
	fg := lipgloss.Color(p.resolve(TokenFg))
	muted := lipgloss.Color(p.resolve(TokenFgMuted))
	primary := lipgloss.Color(p.resolve(TokenPrimary))
	border := lipgloss.Color(p.resolve(TokenBorder))
	borderFocus := lipgloss.Color(p.resolve(TokenBorderFocus))
	sidebar := lipgloss.Color(p.resolve(TokenSidebar))
	selected := lipgloss.Color(p.resolve(TokenSelected))
	success := lipgloss.Color(p.resolve(TokenSuccess))
	warning := lipgloss.Color(p.resolve(TokenWarning))
	err := lipgloss.Color(p.resolve(TokenError))
	accent := lipgloss.Color(p.resolve(TokenAccent))

	s := &Styles{}
	s.Base = lipgloss.NewStyle().Background(bg).Foreground(fg)
	s.Sidebar = lipgloss.NewStyle().Background(sidebar).Foreground(fg)
	s.SidebarItem = lipgloss.NewStyle().Padding(0, 1).Foreground(fg)
	s.SidebarActive = lipgloss.NewStyle().Padding(0, 1).Background(selected).Foreground(primary).Bold(true)
	s.Selected = lipgloss.NewStyle().Background(selected).Foreground(primary)
	s.Main = lipgloss.NewStyle().Background(bg).Foreground(fg)
	s.Panel = lipgloss.NewStyle().Background(surface).Border(lipgloss.NormalBorder()).BorderForeground(border).Padding(0, 1)
	s.Border = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(border)
	s.BorderFocus = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(borderFocus)
	s.Header = lipgloss.NewStyle().Background(surface).Foreground(fg).Bold(true).Padding(0, 1).Border(lipgloss.Border{Bottom: "─"}).BorderBottomForeground(border)
	s.Footer = lipgloss.NewStyle().Background(surface).Foreground(muted).Padding(0, 1).Border(lipgloss.Border{Top: "─"}).BorderTopForeground(border)
	s.Muted = lipgloss.NewStyle().Foreground(muted)
	s.Success = lipgloss.NewStyle().Foreground(success)
	s.Warning = lipgloss.NewStyle().Foreground(warning)
	s.Error = lipgloss.NewStyle().Foreground(err).Bold(true)
	s.Primary = lipgloss.NewStyle().Foreground(primary).Bold(true)
	s.Accent = lipgloss.NewStyle().Foreground(accent)
	s.Composer = lipgloss.NewStyle().Background(surface).Foreground(fg).Border(lipgloss.NormalBorder()).BorderForeground(border).Padding(0, 1)
	s.ComposerFocus = lipgloss.NewStyle().Background(surface).Foreground(fg).Border(lipgloss.NormalBorder()).BorderForeground(borderFocus).Padding(0, 1)
	s.OutputLine = lipgloss.NewStyle().Foreground(fg)
	s.Dialog = lipgloss.NewStyle().Background(surface).Border(lipgloss.NormalBorder()).BorderForeground(borderFocus).Padding(1)
	s.DialogTitle = lipgloss.NewStyle().Foreground(primary).Bold(true).MarginBottom(1)
	s.Help = lipgloss.NewStyle().Foreground(muted).Italic(true)
	return s
}

// PaletteFor returns the palette for the given theme name, falling back to
// Dark.
func PaletteFor(name string) Palette {
	if p, ok := All[name]; ok {
		return p
	}
	return Dark
}
