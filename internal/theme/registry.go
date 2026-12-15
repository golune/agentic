package theme

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ValidationError names the source theme file and the invalid field.
type ValidationError struct {
	Source  string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Source == "" {
		return "theme: " + e.Message
	}
	return "theme " + filepath.Base(e.Source) + ": " + e.Message
}

func loadDir(dir string) ([]Definition, []string, error) {
	if dir == "" {
		return nil, nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	var (
		defs []Definition
		ids  []string
		errs []error
	)
	seen := map[ID]bool{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".json" && ext != ".theme" {
			continue
		}
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			errs = append(errs, &ValidationError{Source: path, Message: err.Error()})
			continue
		}
		def, err := Parse(data, path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if seen[def.ID] {
			errs = append(errs, &ValidationError{Source: path, Message: "duplicate theme id " + string(def.ID)})
			continue
		}
		if err := Register(def); err != nil {
			errs = append(errs, err)
			continue
		}
		seen[def.ID] = true
		defs = append(defs, def)
		ids = append(ids, string(def.ID))
	}
	return defs, ids, errors.Join(errs...)
}

// LoadFile parses and validates one theme file for validation/preview tools.
// It does not register the theme.
func LoadFile(path string) (Definition, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Definition{}, err
	}
	return Parse(data, path)
}

// MarshalDefinition produces a shareable JSON document for a theme. Built-in
// procedural characters cannot be serialized; their palettes, components,
// effects and artwork are included.
func MarshalDefinition(d Definition) ([]byte, error) {
	type componentJSON struct {
		FG        string `json:"fg,omitempty"`
		BG        string `json:"bg,omitempty"`
		Bold      bool   `json:"bold,omitempty"`
		Italic    bool   `json:"italic,omitempty"`
		Underline bool   `json:"underline,omitempty"`
		Faint     bool   `json:"faint,omitempty"`
	}
	out := map[string]any{
		"id":          d.ID,
		"label":       d.Label,
		"description": d.Description,
		"palette": map[string]string{
			"bg":       hexString(d.Palette.BG),
			"surface":  hexString(d.Palette.Surface),
			"selected": hexString(d.Palette.Selected),
			"fg":       hexString(d.Palette.FG),
			"muted":    hexString(d.Palette.Muted),
			"primary":  hexString(d.Palette.Primary),
			"accent":   hexString(d.Palette.Accent),
			"success":  hexString(d.Palette.Success),
			"warning":  hexString(d.Palette.Warning),
			"error":    hexString(d.Palette.Error),
			"border":   hexString(d.Palette.Border),
			"info":     hexString(d.Palette.Info),
		},
		"effects": map[string]any{
			"particles":       d.Effects.Particles,
			"waveform":        d.Effects.Waveform,
			"glow":            d.Effects.Glow,
			"trails":          d.Effects.Trails,
			"scanlines":       d.Effects.Scanlines,
			"particle_glyphs": d.Effects.ParticleGlyphs,
			"glow_speed":      d.Effects.GlowSpeed,
			"trail_length":    d.Effects.TrailLength,
		},
	}
	if d.Light {
		out["light"] = true
	}
	components := map[string]componentJSON{}
	for i := 0; i < int(ComponentCount); i++ {
		s := d.Components[i]
		if !s.Set {
			continue
		}
		components[componentNames[i]] = componentJSON{
			FG: hexString(s.Fg), BG: hexString(s.Bg), Bold: s.Bold,
			Italic: s.Italic, Underline: s.Underline, Faint: s.Faint,
		}
	}
	if len(components) > 0 {
		out["components"] = components
	}
	if d.Artwork != nil {
		art := map[string]any{"type": d.Artwork.Kind}
		switch d.Artwork.Kind {
		case "frames":
			art["frames"] = d.Artwork.Frames
			art["fps"] = d.Artwork.FPS
			art["color_cycle"] = d.Artwork.ColorCycle
			if len(d.Artwork.Colors) > 0 {
				colors := make([]string, len(d.Artwork.Colors))
				for i, c := range d.Artwork.Colors {
					colors[i] = hexString(c)
				}
				art["colors"] = colors
			}
		case "fetch":
			art["logo"] = d.Artwork.Logo
			if len(d.Artwork.Colors) > 0 {
				colors := make([]string, len(d.Artwork.Colors))
				for i, c := range d.Artwork.Colors {
					colors[i] = hexString(c)
				}
				art["colors"] = colors
			}
			art["outer"] = hexString(d.Artwork.Outer)
			art["inner"] = hexString(d.Artwork.Inner)
			art["shading_mode"] = d.Artwork.ShadingMode
			art["shading"] = d.Artwork.Shading
			art["light"] = d.Artwork.Light
			art["spin"] = d.Artwork.Spin
			art["speed"] = d.Artwork.Speed
			art["size"] = d.Artwork.Size
			art["depth"] = d.Artwork.Depth
			art["solid_edges"] = d.Artwork.SolidEdges
		}
		out["artwork"] = art
	}
	return json.MarshalIndent(out, "", "  ")
}

func hexString(c interface{ RGBA() (r, g, b, a uint32) }) string {
	if c == nil {
		return ""
	}
	r, g, b, _ := c.RGBA()
	return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
}
