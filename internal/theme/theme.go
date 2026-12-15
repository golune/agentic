// Package theme defines the visual system shared by Agentic's renderer:
// semantic palettes, per-component styles, visual effects, animated artwork
// and distribution-aware system themes. It has no dependency on the terminal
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
	Miku     ID = "miku"
	Teto     ID = "teto"
	Kagamine ID = "kagamine"
	Gumi     ID = "gumi"
	Ricer    ID = "ricer"
	System   ID = "system"
	Dark     ID = "dark"
	Light    ID = "light"
	Charm    ID = "charm"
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
	{ID: Miku, Label: "Hatsune Miku · cyan / sakura", Description: "Cyan and sakura with an animated wink and peace sign.", Palette: Palette{rgb(0x070e19), rgb(0x0c1c2b), rgb(0x10394a), rgb(0xe2faff), rgb(0x83acc2), rgb(0x38f6e6), rgb(0xff71c3), rgb(0x6af7b4), rgb(0xffafcc), rgb(0xff6183), rgb(0x1b4152), rgb(0x7bdcff)}, Effects: DefaultEffects(), Character: &Character{mikuInks, mikuFrame}},
	{ID: Teto, Label: "Kasane Teto · crimson / brass", Description: "Crimson and brass with bouncing curls and a thumbs-down gesture.", Palette: Palette{rgb(0x160c13), rgb(0x29151f), rgb(0x611e37), rgb(0xfff2f4), rgb(0xd2a5b3), rgb(0xff6183), rgb(0xffcf72), rgb(0xfadea3), rgb(0xff9eac), rgb(0xff5d7a), rgb(0x5c2b3b), rgb(0xffb3c4)}, Effects: DefaultEffects(), Character: &Character{tetoInks, tetoFrame}},
	{ID: Kagamine, Label: "Kagamine Rin & Len · gold / amber", Description: "Gold and amber. Rin and Len exchange places through a portal.", Palette: Palette{rgb(0x141007), rgb(0x261d0c), rgb(0x544013), rgb(0xfffcf2), rgb(0xd5bc83), rgb(0xffed47), rgb(0xff9c32), rgb(0xfff8d3), rgb(0xffbb66), rgb(0xff7a59), rgb(0x59471a), rgb(0xffe68a)}, Effects: DefaultEffects(), Character: &Character{kagamineInks, kagamineFrame}},
	{ID: Gumi, Label: "GUMI · lime / tangerine", Description: "Lime and tangerine. GUMI winks, sings and opens her arms.", Palette: Palette{rgb(0x08140e), rgb(0x11271c), rgb(0x28482b), rgb(0xf3ffef), rgb(0x9fc49c), rgb(0xb2fa42), rgb(0xff9b42), rgb(0x65f6a6), rgb(0xff96ba), rgb(0xff6b7f), rgb(0x2b4a31), rgb(0xd8ff7a)}, Effects: DefaultEffects(), Character: &Character{gumiInks, gumiFrame}},
	{ID: Ricer, Label: "Ricer · neon grid showcase", Description: "Default showcase for ricers: neon grid artwork, glow, particles, trails and component overrides.", Palette: Palette{rgb(0x050711), rgb(0x0b1022), rgb(0x1d2a55), rgb(0xf2f7ff), rgb(0x8292b8), rgb(0x35f2ff), rgb(0xff4fd8), rgb(0x5dffa8), rgb(0xffd166), rgb(0xff5d73), rgb(0x27365f), rgb(0x7bd7ff)}, Components: ricerComponents(), Effects: Effects{Particles: true, Waveform: true, Glow: true, Trails: true, Scanlines: true, ParticleGlyphs: "·⋅✦⋆♪✧♫∘◆◇", GlowSpeed: 4.2, TrailLength: 14}, Artwork: &Artwork{Kind: "frames", Frames: ricerFrames(), FPS: 7, ColorCycle: true}},
	{ID: Dark, Label: "Midnight · dark", Description: "Quiet violet midnight palette with an animated spectrum.", Palette: Palette{rgb(0x14131c), rgb(0x201f2c), rgb(0x393052), rgb(0xeeeaf7), rgb(0xa19ab7), rgb(0xbb99ff), rgb(0xff85c6), rgb(0x62dfbe), rgb(0xffc174), rgb(0xff6f91), rgb(0x342f47), rgb(0x9cc8ff)}, Effects: DefaultEffects()},
	{ID: Light, Label: "Daylight · light", Description: "Bright violet and rose palette for light terminals.", Palette: Palette{rgb(0xfaf8ff), rgb(0xeeeaf6), rgb(0xe0d7ff), rgb(0x272237), rgb(0x665e7c), rgb(0x6630c1), rgb(0xa52373), rgb(0x087b5a), rgb(0xaa460c), rgb(0xb3263f), rgb(0xc9bfdf), rgb(0x225ea8)}, Effects: DefaultEffects(), Light: true},
	{ID: Charm, Label: "Candy · charm", Description: "Pink, gold and mint with a sweet terminal glow.", Palette: Palette{rgb(0x13111b), rgb(0x211e2b), rgb(0x423052), rgb(0xf6efff), rgb(0xa89bb9), rgb(0xff80bf), rgb(0xf9dc5c), rgb(0x57e3b0), rgb(0xff9659), rgb(0xff6d8d), rgb(0x493757), rgb(0x86d9ff)}, Effects: DefaultEffects()},
}

// Builtins returns the immutable built-in themes in display order. System is
// resolved dynamically and included at the end.
func Builtins() []Definition {
	catalog := slices.Clone(builtinCatalog)
	catalog = append(catalog, SystemDefinition())
	return catalog
}

// All returns built-in themes followed by loaded user themes.
func All() []Definition {
	registry.RLock()
	custom := slices.Clone(registry.custom)
	registry.RUnlock()
	return append(Builtins(), custom...)
}

// Lookup resolves an ID and falls back to Dark when the theme or its assets are
// unavailable. Use Resolve when the caller needs to report the fallback.
func Lookup(id ID) Definition {
	if d, ok := Resolve(id); ok {
		return d
	}
	for _, d := range builtinCatalog {
		if d.ID == Dark {
			return d
		}
	}
	return builtinCatalog[0]
}

// Resolve returns a theme without fallback.
func Resolve(id ID) (Definition, bool) {
	if id == System {
		d := SystemDefinition()
		return d, true
	}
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
