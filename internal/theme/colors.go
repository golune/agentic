package theme

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

var namedColors = map[string]color.RGBA{
	"black":   {0, 0, 0, 255},
	"white":   {255, 255, 255, 255},
	"red":     {255, 0, 0, 255},
	"green":   {0, 176, 80, 255},
	"yellow":  {255, 210, 0, 255},
	"blue":    {40, 110, 255, 255},
	"magenta": {230, 70, 200, 255},
	"purple":  {150, 80, 255, 255},
	"cyan":    {0, 220, 230, 255},
	"orange":  {255, 140, 30, 255},
	"pink":    {255, 110, 170, 255},
	"gray":    {128, 128, 128, 255},
	"grey":    {128, 128, 128, 255},
	"silver":  {200, 200, 200, 255},
	"teal":    {0, 150, 140, 255},
	"lime":    {150, 230, 60, 255},
	"indigo":  {75, 70, 190, 255},
	"violet":  {150, 90, 255, 255},
}

// ParseColor accepts #rgb, #rrggbb, rgb(r,g,b) and common color names.
func ParseColor(text string) (color.Color, error) {
	s := strings.ToLower(strings.TrimSpace(text))
	if s == "" {
		return nil, fmt.Errorf("empty color")
	}
	if named, ok := namedColors[s]; ok {
		return named, nil
	}
	if strings.HasPrefix(s, "#") {
		s = s[1:]
	}
	if len(s) == 3 || len(s) == 6 {
		for _, r := range s {
			if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
				return nil, fmt.Errorf("invalid color %q", text)
			}
		}
	}
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) == 6 {
		n, err := strconv.ParseUint(s, 16, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid color %q", text)
		}
		return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}, nil
	}
	if strings.HasPrefix(s, "rgb(") && strings.HasSuffix(s, ")") {
		parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(s, "rgb("), ")"), ",")
		if len(parts) == 3 {
			var vals [3]uint8
			for i, p := range parts {
				v, err := strconv.Atoi(strings.TrimSpace(p))
				if err != nil || v < 0 || v > 255 {
					return nil, fmt.Errorf("invalid color %q", text)
				}
				vals[i] = uint8(v)
			}
			return color.RGBA{vals[0], vals[1], vals[2], 255}, nil
		}
	}
	return nil, fmt.Errorf("invalid color %q (use #rrggbb, #rgb, rgb(r,g,b) or a color name)", text)
}

func resolveColor(p Palette, text string) (color.Color, error) {
	text = strings.TrimSpace(text)
	if text == "" || strings.EqualFold(text, "default") || strings.EqualFold(text, "none") {
		return nil, nil
	}
	if c, ok := p.Resolve(text); ok {
		return c, nil
	}
	return ParseColor(text)
}

func mix(a, b color.Color, t float64) color.Color {
	if a == nil {
		a = color.RGBA{0, 0, 0, 255}
	}
	if b == nil {
		b = color.RGBA{255, 255, 255, 255}
	}
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	t = clamp01(t)
	f := func(x, y uint32) uint8 { return uint8((float64(x)*(1-t) + float64(y)*t) / 257) }
	return color.RGBA{f(ar, br), f(ag, bg), f(ab, bb), 255}
}

// gradientColor samples a color gradient at position 0..1. It is shared by
// frame artwork and the System fetch logo.
func gradientColor(colors []color.Color, pos float64) color.Color {
	if len(colors) == 0 {
		return nil
	}
	if len(colors) == 1 {
		return colors[0]
	}
	pos = clamp01(pos)
	scaled := pos * float64(len(colors)-1)
	i := min(len(colors)-2, int(scaled))
	return mix(colors[i], colors[i+1], scaled-float64(i))
}

// derivePalette fills omitted semantic roles from the supplied base colors.
// This keeps small user themes concise while still supporting complete palettes.
func derivePalette(raw map[string]string) (Palette, error) {
	p := Palette{
		BG: rgb(0x14131c), Surface: rgb(0x201f2c), Selected: rgb(0x393052),
		FG: rgb(0xeeeaf7), Muted: rgb(0xa19ab7), Primary: rgb(0xbb99ff),
		Accent: rgb(0xff85c6), Success: rgb(0x62dfbe), Warning: rgb(0xffc174),
		Error: rgb(0xff6f91), Border: rgb(0x342f47), Info: rgb(0x9cc8ff),
	}
	has := map[string]bool{}
	for key, value := range raw {
		c, err := ParseColor(value)
		if err != nil {
			return Palette{}, fmt.Errorf("palette.%s: %w", key, err)
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "bg", "background", "base", "back":
			p.BG, has["bg"] = c, true
		case "surface", "panel":
			p.Surface, has["surface"] = c, true
		case "selected", "selection", "highlight":
			p.Selected, has["selected"] = c, true
		case "fg", "foreground", "text":
			p.FG, has["fg"] = c, true
		case "muted", "dim", "subtle":
			p.Muted, has["muted"] = c, true
		case "primary", "brand":
			p.Primary, has["primary"] = c, true
		case "accent", "secondary":
			p.Accent, has["accent"] = c, true
		case "success", "ok":
			p.Success, has["success"] = c, true
		case "warning", "warn":
			p.Warning, has["warning"] = c, true
		case "error", "danger", "failed":
			p.Error, has["error"] = c, true
		case "border", "rule", "line":
			p.Border, has["border"] = c, true
		case "info":
			p.Info, has["info"] = c, true
		default:
			return Palette{}, fmt.Errorf("palette.%s: unknown semantic color", key)
		}
	}
	if !has["surface"] {
		p.Surface = mix(p.BG, p.FG, .06)
	}
	if !has["selected"] {
		p.Selected = mix(p.Surface, p.Primary, .34)
	}
	if !has["muted"] {
		p.Muted = mix(p.BG, p.FG, .58)
	}
	if !has["border"] {
		p.Border = mix(p.Surface, p.FG, .18)
	}
	if !has["accent"] {
		p.Accent = mix(p.Primary, p.FG, .22)
	}
	if !has["success"] {
		if luminance(p.BG) > .62 {
			p.Success = rgb(0x087b5a)
		} else {
			p.Success = rgb(0x62dfbe)
		}
	}
	if !has["warning"] {
		if luminance(p.BG) > .62 {
			p.Warning = rgb(0xaa460c)
		} else {
			p.Warning = rgb(0xffc174)
		}
	}
	if !has["error"] {
		if luminance(p.BG) > .62 {
			p.Error = rgb(0xb3263f)
		} else {
			p.Error = rgb(0xff6f91)
		}
	}
	if !has["info"] {
		p.Info = mix(p.Primary, p.FG, .25)
	}
	return p, nil
}
