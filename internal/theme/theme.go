// Package theme defines the visual system shared by Agentic's renderer:
// semantic palettes, per-component styles, visual effects, animated artwork
// and custom themes. It has no dependency on the terminal
// lifecycle.
package theme

import (
	"image/color"
	"math"
	"slices"
	"strings"
	"sync"
)

type ID string

const (
	Matte    ID = "matte"
	Miku     ID = "miku"
	Teto     ID = "teto"
	Kagamine ID = "kagamine"
	Gumi     ID = "gumi"
)

// Palette holds semantic color roles. Every component and effect resolves its
// colors through these roles so a theme can change the whole interface without
// editing renderer code.
type Palette struct {
	BG, Surface, Selected, FG, Muted, Primary, Accent, Success, Warning color.Color
	Error, Border, Info                                                 color.Color
}

// Component identifies a reusable interface region that can carry its own
// style override.
type Component int

const (
	ComponentBrand Component = iota
	ComponentHeader
	ComponentStatus
	ComponentFooter
	ComponentSidebar
	ComponentTabs
	ComponentList
	ComponentSelected
	ComponentEditor
	ComponentComposer
	ComponentMenu
	ComponentDialog
	ComponentBorder
	ComponentChat
	ComponentUser
	ComponentAssistant
	ComponentTool
	ComponentDecision
	ComponentReasoning
	ComponentError
	ComponentWarning
	ComponentSuccess
	ComponentMuted
	ComponentAccent
	ComponentCount
)

var componentNames = [...]string{
	"brand", "header", "status", "footer", "sidebar", "tabs", "list",
	"selected", "editor", "composer", "menu", "dialog", "border", "chat",
	"user", "assistant", "tool", "decision", "reasoning", "error", "warning",
	"success", "muted", "accent",
}

// ComponentNames returns every styleable component name in stable order.
func ComponentNames() []string { return slices.Clone(componentNames[:]) }

// ParseComponent resolves a component name, accepting a few friendly aliases.
func ParseComponent(name string) (Component, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, "_", "-")
	switch name {
	case "logo", "wordmark":
		name = "brand"
	case "title", "topbar", "top-bar":
		name = "header"
	case "bottom", "help":
		name = "footer"
	case "side", "sessions":
		name = "sidebar"
	case "tab", "dashboard-tabs":
		name = "tabs"
	case "item", "row", "dashboard":
		name = "list"
	case "selection", "select", "highlight":
		name = "selected"
	case "input", "textarea":
		name = "editor"
	case "prompt", "panel":
		name = "composer"
	case "picker", "overlay":
		name = "menu"
	case "modal", "popup":
		name = "dialog"
	case "rule", "divider", "frame":
		name = "border"
	case "conversation", "transcript":
		name = "chat"
	case "you", "human":
		name = "user"
	case "agent", "reply":
		name = "assistant"
	case "tools", "result":
		name = "tool"
	case "room", "room-decision":
		name = "decision"
	case "thinking", "reason":
		name = "reasoning"
	case "danger", "fail", "failed":
		name = "error"
	case "warn":
		name = "warning"
	case "ok":
		name = "success"
	case "dim", "subtle":
		name = "muted"
	case "primary", "secondary":
		name = "accent"
	}
	for i, n := range componentNames {
		if n == name {
			return Component(i), true
		}
	}
	return 0, false
}

// Style describes one component's text style. Set false means the renderer
// uses its built-in default for that component. When Set is true, the style
// replaces the default attributes for that component.
type Style struct {
	Fg, Bg                         color.Color
	Bold, Italic, Underline, Faint bool
	Set                            bool
}

// Effects controls optional visual effects. Zero values are valid and mean
// effects are disabled, except where a renderer supplies a default fallback.
type Effects struct {
	Particles      bool
	Waveform       bool
	Glow           bool
	Trails         bool
	Scanlines      bool
	ParticleGlyphs string
	GlowSpeed      float64
	TrailLength    int
}

// DefaultEffects returns the standard effect set used by built-in themes.
func DefaultEffects() Effects {
	return Effects{
		Particles: true, Waveform: true, Glow: true, Trails: true,
		ParticleGlyphs: "·⋅⋆✦·♪✧♫∘♪", GlowSpeed: 3,
	}
}

// Artwork is an animated artwork slot. Kind is "frames" for text frame
// animation or "fetch" for a rotating 3D logo relief.
type Artwork struct {
	Kind        string
	Frames      []string
	FPS         float64
	Colors      []color.Color
	ColorCycle  bool
	Logo        []string
	Outer       color.Color
	Inner       color.Color
	Shading     string
	ShadingMode string
	Light       string
	Spin        string
	Speed       float64
	Size        float64
	Depth       float64
	SolidEdges  bool

	fetch *fetchModel
}

// Definition is one complete theme. It is comparable: dynamic artwork and
// character data live behind pointers, so callers can compare two definitions.
type Definition struct {
	ID          ID
	Label       string
	Description string
	Palette     Palette
	Components  [ComponentCount]Style
	Effects     Effects
	Character   *Character
	Artwork     *Artwork
	Light       bool
	Custom      bool
	Source      string
}

// IsLight reports whether the theme is intended for a light terminal.
func (d Definition) IsLight() bool {
	if d.Light {
		return true
	}
	return luminance(d.Palette.BG) > 0.62
}

// Style returns the component's override, if one exists.
func (d Definition) Style(c Component) Style {
	if c < 0 || c >= ComponentCount {
		return Style{}
	}
	return d.Components[c]
}

// Resolve returns a semantic palette color for a token name.
func (p Palette) Resolve(name string) (color.Color, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "bg", "background", "base", "back":
		return p.BG, true
	case "surface", "panel":
		return p.Surface, true
	case "selected", "selection", "highlight":
		return p.Selected, true
	case "fg", "foreground", "text":
		return p.FG, true
	case "muted", "dim", "subtle":
		return p.Muted, true
	case "primary", "brand":
		return p.Primary, true
	case "accent", "secondary":
		return p.Accent, true
	case "success", "ok":
		return p.Success, true
	case "warning", "warn":
		return p.Warning, true
	case "error", "danger", "failed":
		return p.Error, true
	case "border", "rule", "line":
		return p.Border, true
	case "info":
		return p.Info, true
	}
	return nil, false
}

func rgb(n uint32) color.Color {
	return color.RGBA{R: byte(n >> 16), G: byte(n >> 8), B: byte(n), A: 255}
}

func luminance(c color.Color) float64 {
	if c == nil {
		return 0
	}
	r, g, b, _ := c.RGBA()
	return (.2126*float64(r) + .7152*float64(g) + .0722*float64(b)) / 65535
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return max(0, min(1, v))
}

// registry is guarded because runtime reloads can run while a frame renders.
var registry struct {
	sync.RWMutex
	custom []Definition
}

var builtinCatalog = []Definition{
	{ID: Matte, Label: "Matte Graphite", Description: "Layered graphite surfaces with blue controls and individual session colors.", Palette: Palette{
		BG: rgb(0x171719), Surface: rgb(0x1e1e20), Selected: rgb(0x39393d), FG: rgb(0xf2f2f7), Muted: rgb(0xaeaeb2), Primary: rgb(0x70b7ff), Accent: rgb(0x64d2ff), Success: rgb(0x57d777), Warning: rgb(0xffb340), Error: rgb(0xff7169), Border: rgb(0x45454a), Info: rgb(0xb5adff)}},
	{ID: Miku, Label: "Hatsune Miku · cyan / sakura", Description: "Showcase theme: cyan and sakura with an animated wink and peace sign.", Palette: Palette{
		BG: rgb(0x131a20), Surface: rgb(0x19242b), Selected: rgb(0x2c424b), FG: rgb(0xeaf4f7), Muted: rgb(0xa3bac4), Primary: rgb(0x65dfd6), Accent: rgb(0xf09dc8), Success: rgb(0x76d9a1), Warning: rgb(0xf8bc76), Error: rgb(0xff818e), Border: rgb(0x38505b), Info: rgb(0x85c8f5)}, Effects: DefaultEffects(), Character: &Character{mikuInks, mikuFrame}},
	{ID: Teto, Label: "Kasane Teto · crimson / brass", Description: "Crimson and brass with bouncing curls and a thumbs-down gesture.", Palette: Palette{
		BG: rgb(0x1d161c), Surface: rgb(0x271e24), Selected: rgb(0x47323d), FG: rgb(0xf8eff2), Muted: rgb(0xc4aeb7), Primary: rgb(0xfa859e), Accent: rgb(0xe9bf78), Success: rgb(0x77d7ac), Warning: rgb(0xf6bb73), Error: rgb(0xff7869), Border: rgb(0x533a45), Info: rgb(0xdcb0eb)}, Effects: DefaultEffects(), Character: &Character{tetoInks, tetoFrame}},
	{ID: Kagamine, Label: "Kagamine Rin & Len · gold / amber", Description: "Gold and amber. Rin and Len exchange places through a portal.", Palette: Palette{
		BG: rgb(0x1d1b16), Surface: rgb(0x26241d), Selected: rgb(0x45402e), FG: rgb(0xf7f4e9), Muted: rgb(0xbfb9a7), Primary: rgb(0xf2d56e), Accent: rgb(0xf5ac68), Success: rgb(0x82d7a8), Warning: rgb(0xffb46b), Error: rgb(0xff8479), Border: rgb(0x514a36), Info: rgb(0xa5c8f3)}, Effects: DefaultEffects(), Character: &Character{kagamineInks, kagamineFrame}},
	{ID: Gumi, Label: "GUMI · lime / tangerine", Description: "Lime and tangerine. GUMI winks, sings and opens her arms.", Palette: Palette{
		BG: rgb(0x161c19), Surface: rgb(0x1d2621), Selected: rgb(0x344536), FG: rgb(0xeff6ef), Muted: rgb(0xaabfaf), Primary: rgb(0xb0df76), Accent: rgb(0xf4ab70), Success: rgb(0x68d8ab), Warning: rgb(0xf8c875), Error: rgb(0xff8487), Border: rgb(0x405445), Info: rgb(0x93cddd)}, Effects: DefaultEffects(), Character: &Character{gumiInks, gumiFrame}},
}

func Builtins() []Definition { return slices.Clone(builtinCatalog) }

// All returns built-in themes followed by loaded user themes.
func All() []Definition {
	registry.RLock()
	custom := slices.Clone(registry.custom)
	registry.RUnlock()
	return append(Builtins(), custom...)
}

// Lookup resolves an ID and falls back to Matte when the theme or its assets are
// unavailable. Use Resolve when the caller needs to report the fallback.
func Lookup(id ID) Definition {
	if d, ok := Resolve(id); ok {
		return d
	}
	return builtinCatalog[0]
}

// Resolve returns a theme without fallback.
func Resolve(id ID) (Definition, bool) {
	for _, d := range builtinCatalog {
		if d.ID == id {
			return d, true
		}
	}
	registry.RLock()
	defer registry.RUnlock()
	for _, d := range registry.custom {
		if d.ID == id {
			return d, true
		}
	}
	return Definition{}, false
}

// Reload replaces the user theme set from dir and returns the loaded IDs plus
// any validation errors. A missing directory is not an error. Valid themes in
// a directory with invalid siblings still load.
func Reload(dir string) ([]string, error) {
	custom, ids, err := loadDir(dir)
	registry.Lock()
	registry.custom = custom
	registry.Unlock()
	return ids, err
}

// Register adds a custom theme at runtime. Built-in IDs are reserved.
func Register(d Definition) error {
	if d.ID == "" {
		return &ValidationError{Source: d.Source, Message: "theme id is required"}
	}
	for _, b := range builtinCatalog {
		if b.ID == d.ID {
			return &ValidationError{Source: d.Source, Message: "theme id conflicts with built-in " + string(d.ID)}
		}
	}
	d.Custom = true
	registry.Lock()
	defer registry.Unlock()
	for i := range registry.custom {
		if registry.custom[i].ID == d.ID {
			registry.custom[i] = d
			return nil
		}
	}
	registry.custom = append(registry.custom, d)
	return nil
}

// ResetCustom clears all user themes. It is useful for isolated tests.
func ResetCustom() {
	registry.Lock()
	registry.custom = nil
	registry.Unlock()
}
