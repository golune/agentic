package theme

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type rawStyle struct {
	FG         string `json:"fg"`
	Foreground string `json:"foreground"`
	Color      string `json:"color"`
	BG         string `json:"bg"`
	Background string `json:"background"`
	Bold       bool   `json:"bold"`
	Italic     bool   `json:"italic"`
	Underline  bool   `json:"underline"`
	Faint      bool   `json:"faint"`
	Dim        bool   `json:"dim"`
}

type rawEffects struct {
	Particles      *bool   `json:"particles"`
	Waveform       *bool   `json:"waveform"`
	Glow           *bool   `json:"glow"`
	Trails         *bool   `json:"trails"`
	Scanlines      *bool   `json:"scanlines"`
	ParticleGlyphs string  `json:"particle_glyphs"`
	GlowSpeed      float64 `json:"glow_speed"`
	TrailLength    int     `json:"trail_length"`
}

type rawArtwork struct {
	Type        string   `json:"type"`
	Kind        string   `json:"kind"`
	Frames      []string `json:"frames"`
	FPS         *float64 `json:"fps"`
	Colors      []string `json:"colors"`
	ColorCycle  *bool    `json:"color_cycle"`
	Logo        lines    `json:"logo"`
	Outer       string   `json:"outer"`
	Inner       string   `json:"inner"`
	Shading     string   `json:"shading"`
	ShadingMode string   `json:"shading_mode"`
	Light       string   `json:"light"`
	Spin        string   `json:"spin"`
	Speed       float64  `json:"speed"`
	Size        float64  `json:"size"`
	Depth       float64  `json:"depth"`
	SolidEdges  bool     `json:"solid_edges"`
}

// lines accepts either an array of lines or a newline-separated string.
type lines []string

func (l *lines) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	if data[0] == '[' {
		var arr []string
		if err := json.Unmarshal(data, &arr); err != nil {
			return err
		}
		*l = arr
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	*l = strings.Split(s, "\n")
	return nil
}

type rawTheme struct {
	ID          string              `json:"id"`
	Label       string              `json:"label"`
	Name        string              `json:"name"`
	Title       string              `json:"title"`
	Description string              `json:"description"`
	Author      string              `json:"author"`
	Light       *bool               `json:"light"`
	Palette     map[string]string   `json:"palette"`
	Components  map[string]rawStyle `json:"components"`
	Styles      map[string]rawStyle `json:"styles"`
	Effects     *rawEffects         `json:"effects"`
	Artwork     *rawArtwork         `json:"artwork"`
}

func cleanArtText(s string) (string, error) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n':
			b.WriteRune(r)
		case r == '\t':
			b.WriteString("  ")
		case r == utf8.RuneError:
			return "", fmt.Errorf("artwork contains invalid UTF-8")
		case unicode.IsControl(r):
			return "", fmt.Errorf("artwork contains control character U+%04X (plain text only)", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String(), nil
}

// Parse validates a JSON theme document. path is used only in error messages.
func Parse(data []byte, path string) (Definition, error) {
	var raw rawTheme
	if err := json.Unmarshal(data, &raw); err != nil {
		return Definition{}, &ValidationError{Source: path, Message: "invalid JSON: " + err.Error()}
	}
	id := strings.TrimSpace(raw.ID)
	if id == "" {
		return Definition{}, &ValidationError{Source: path, Message: "id is required"}
	}
	if len(id) > 64 {
		return Definition{}, &ValidationError{Source: path, Message: "id must be at most 64 characters"}
	}
	for _, r := range id {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return Definition{}, &ValidationError{Source: path, Message: fmt.Sprintf("id %q may only use lowercase letters, digits, - and _", id)}
		}
	}
	for _, c := range builtinCatalog {
		if string(c.ID) == id || id == string(System) {
			return Definition{}, &ValidationError{Source: path, Message: "theme id conflicts with built-in " + id}
		}
	}
	label := strings.TrimSpace(raw.Label)
	if label == "" {
		label = strings.TrimSpace(raw.Name)
	}
	if label == "" {
		label = strings.TrimSpace(raw.Title)
	}
	if label == "" {
		label = id
	}
	palette, err := derivePalette(raw.Palette)
	if err != nil {
		return Definition{}, &ValidationError{Source: path, Message: err.Error()}
	}
	def := Definition{
		ID: ID(id), Label: label, Description: strings.TrimSpace(raw.Description),
		Palette: palette, Effects: DefaultEffects(), Custom: true, Source: path,
	}
	if raw.Light != nil {
		def.Light = *raw.Light
	} else {
		def.Light = luminance(palette.BG) > .62
	}
	if raw.Effects != nil {
		def.Effects = parseEffects(*raw.Effects)
	}
	for _, group := range []map[string]rawStyle{raw.Components, raw.Styles} {
		for name, spec := range group {
			comp, ok := ParseComponent(name)
			if !ok {
				return Definition{}, &ValidationError{Source: path, Message: fmt.Sprintf("unknown component %q", name)}
			}
			style, err := parseStyle(palette, spec)
			if err != nil {
				return Definition{}, &ValidationError{Source: path, Message: fmt.Sprintf("component %s: %v", name, err)}
			}
			def.Components[comp] = style
		}
	}
	if raw.Artwork != nil {
		art, err := parseArtwork(palette, *raw.Artwork)
		if err != nil {
			return Definition{}, &ValidationError{Source: path, Message: "artwork: " + err.Error()}
		}
		def.Artwork = art
	}
	return def, nil
}

func parseEffects(raw rawEffects) Effects {
	e := DefaultEffects()
	if raw.Particles != nil {
		e.Particles = *raw.Particles
	}
	if raw.Waveform != nil {
		e.Waveform = *raw.Waveform
	}
	if raw.Glow != nil {
		e.Glow = *raw.Glow
	}
	if raw.Trails != nil {
		e.Trails = *raw.Trails
	}
	if raw.Scanlines != nil {
		e.Scanlines = *raw.Scanlines
	}
	if raw.ParticleGlyphs != "" {
		e.ParticleGlyphs = raw.ParticleGlyphs
		if len([]rune(e.ParticleGlyphs)) > 32 {
			e.ParticleGlyphs = string([]rune(e.ParticleGlyphs)[:32])
		}
	}
	if raw.GlowSpeed > 0 {
		e.GlowSpeed = min(20, max(.2, raw.GlowSpeed))
	}
	if raw.TrailLength > 0 {
		e.TrailLength = min(40, raw.TrailLength)
	}
	return e
}

func parseStyle(p Palette, raw rawStyle) (Style, error) {
	fgText := raw.FG
	if fgText == "" {
		fgText = raw.Foreground
	}
	if fgText == "" {
		fgText = raw.Color
	}
	bgText := raw.BG
	if bgText == "" {
		bgText = raw.Background
	}
	fg, err := resolveColor(p, fgText)
	if err != nil {
		return Style{}, fmt.Errorf("fg: %w", err)
	}
	bg, err := resolveColor(p, bgText)
	if err != nil {
		return Style{}, fmt.Errorf("bg: %w", err)
	}
	return Style{Fg: fg, Bg: bg, Bold: raw.Bold, Italic: raw.Italic, Underline: raw.Underline, Faint: raw.Faint || raw.Dim, Set: true}, nil
}

func parseArtwork(p Palette, raw rawArtwork) (*Artwork, error) {
	kind := strings.ToLower(strings.TrimSpace(raw.Type))
	if kind == "" {
		kind = strings.ToLower(strings.TrimSpace(raw.Kind))
	}
	if kind == "" {
		if len(raw.Frames) > 0 {
			kind = "frames"
		} else if len(raw.Logo) > 0 {
			kind = "fetch"
		}
	}
	a := &Artwork{
		Kind: kind, ColorCycle: true, FPS: 8, Speed: 1, Size: 1, Depth: 1,
		Shading: raw.Shading, ShadingMode: strings.ToLower(strings.TrimSpace(raw.ShadingMode)),
		Light: strings.ToLower(strings.TrimSpace(raw.Light)), Spin: strings.ToLower(strings.TrimSpace(raw.Spin)),
		SolidEdges: raw.SolidEdges,
	}
	if raw.FPS != nil {
		a.FPS = *raw.FPS
	}
	if raw.ColorCycle != nil {
		a.ColorCycle = *raw.ColorCycle
	}
	switch kind {
	case "frames":
		if len(raw.Frames) == 0 {
			return nil, fmt.Errorf("frames artwork requires at least one frame")
		}
		if len(raw.Frames) > 256 {
			return nil, fmt.Errorf("frames artwork supports at most 256 frames")
		}
		if a.FPS < 1 || a.FPS > 60 {
			return nil, fmt.Errorf("fps must be 1–60")
		}
		for _, frame := range raw.Frames {
			clean, err := cleanArtText(frame)
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(clean) == "" {
				return nil, fmt.Errorf("frames must not be empty")
			}
			if strings.Count(clean, "\n") > 60 {
				return nil, fmt.Errorf("frame exceeds 60 lines")
			}
			a.Frames = append(a.Frames, clean)
		}
		names := raw.Colors
		if len(names) == 0 {
			names = []string{"primary", "accent"}
		}
		if len(names) > 12 {
			return nil, fmt.Errorf("at most 12 gradient colors")
		}
		for _, name := range names {
			c, err := resolveColor(p, name)
			if err != nil || c == nil {
				return nil, fmt.Errorf("colors: invalid color %q", name)
			}
			a.Colors = append(a.Colors, c)
		}
	case "fetch":
		logoLines := raw.Logo
		var logo []string
		for _, line := range logoLines {
			clean, err := cleanArtText(line)
			if err != nil {
				return nil, err
			}
			logo = append(logo, strings.TrimRight(clean, " "))
		}
		for len(logo) > 0 && strings.TrimSpace(logo[0]) == "" {
			logo = logo[1:]
		}
		for len(logo) > 0 && strings.TrimSpace(logo[len(logo)-1]) == "" {
			logo = logo[:len(logo)-1]
		}
		if len(logo) == 0 {
			return nil, fmt.Errorf("fetch artwork requires logo lines")
		}
		if len(logo) > 64 {
			return nil, fmt.Errorf("fetch logo supports at most 64 lines")
		}
		for _, line := range logo {
			if len([]rune(line)) > 128 {
				return nil, fmt.Errorf("fetch logo lines support at most 128 columns")
			}
		}
		a.Logo = logo
		if len(raw.Colors) > 12 {
			return nil, fmt.Errorf("at most 12 gradient colors")
		}
		for _, name := range raw.Colors {
			c, err := resolveColor(p, name)
			if err != nil || c == nil {
				return nil, fmt.Errorf("colors: invalid color %q", name)
			}
			a.Colors = append(a.Colors, c)
		}
		if raw.Outer != "" {
			c, err := resolveColor(p, raw.Outer)
			if err != nil || c == nil {
				return nil, fmt.Errorf("outer: invalid color %q", raw.Outer)
			}
			a.Outer = c
		} else {
			a.Outer = p.Accent
		}
		if raw.Inner != "" {
			c, err := resolveColor(p, raw.Inner)
			if err != nil || c == nil {
				return nil, fmt.Errorf("inner: invalid color %q", raw.Inner)
			}
			a.Inner = c
		} else {
			a.Inner = p.Primary
		}
		if a.ShadingMode == "" {
			a.ShadingMode = "ascii"
		}
		switch a.ShadingMode {
		case "ascii", "blocks", "sextants":
		default:
			return nil, fmt.Errorf("shading_mode must be ascii, blocks or sextants")
		}
		if raw.Shading != "" {
			clean, err := cleanArtText(raw.Shading)
			if err != nil {
				return nil, err
			}
			clean = strings.ReplaceAll(clean, "\n", "")
			a.Shading = string([]rune(clean)[:min(32, len([]rune(clean)))])
			if a.Shading == "" {
				return nil, fmt.Errorf("shading ramp is empty")
			}
			a.ShadingMode = "ascii"
		}
		if a.Light == "" {
			a.Light = "top-left"
		}
		switch a.Light {
		case "top-left", "top-right", "top", "left", "right", "front", "bottom-left", "bottom-right":
		default:
			return nil, fmt.Errorf("unknown light %q", a.Light)
		}
		if a.Spin == "" {
			a.Spin = "xy"
		}
		a.Spin = strings.ToLower(a.Spin)
		if strings.Trim(a.Spin, "xyz") != "" || a.Spin == "" {
			return nil, fmt.Errorf("spin must combine x, y and z (for example xy or xyz)")
		}
		if raw.Speed != 0 {
			if raw.Speed < 0 || raw.Speed > 10 {
				return nil, fmt.Errorf("speed must be 0–10")
			}
			a.Speed = raw.Speed
		}
		if raw.Size != 0 {
			if raw.Size < .5 || raw.Size > 5 {
				return nil, fmt.Errorf("size must be 0.5–5")
			}
			a.Size = raw.Size
		}
		if raw.Depth != 0 {
			if raw.Depth < .1 || raw.Depth > 10 {
				return nil, fmt.Errorf("depth must be 0.1–10")
			}
			a.Depth = raw.Depth
		}
		a.fetch = buildFetch(a)
	default:
		return nil, fmt.Errorf("unknown artwork type %q (use frames or fetch)", kind)
	}
	return a, nil
}

// ThemeDirectory returns the standard user theme directory beside configPath.
func ThemeDirectory(configPath string) string {
	if dir := os.Getenv("AGENTIC_THEME_DIR"); dir != "" {
		return dir
	}
	if configPath == "" {
		configPath = "agentic.json"
	}
	return filepath.Join(filepath.Dir(configPath), "themes")
}
