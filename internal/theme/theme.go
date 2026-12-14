// Package theme keeps the palette, picker entry and optional character together.
// It has no dependency on the renderer or terminal lifecycle.
package theme

import (
	"image/color"
	"slices"
)

type ID string

const (
	Miku     ID = "miku"
	Teto     ID = "teto"
	Kagamine ID = "kagamine"
	Gumi     ID = "gumi"
	Dark     ID = "dark"
	Light    ID = "light"
	Charm    ID = "charm"
)

type Palette struct{ BG, Surface, Selected, FG, Muted, Primary, Accent, Success, Warning color.Color }
type Definition struct {
	ID        ID
	Label     string
	Palette   Palette
	Character *Character
}

func rgb(n uint32) color.Color {
	return color.RGBA{R: byte(n >> 16), G: byte(n >> 8), B: byte(n), A: 255}
}

var catalog = []Definition{
	{Miku, "Hatsune Miku · cyan / sakura",
		Palette{rgb(0x070e19), rgb(0x0c1c2b), rgb(0x10394a), rgb(0xe2faff), rgb(0x83acc2), rgb(0x38f6e6), rgb(0xff71c3), rgb(0x6af7b4), rgb(0xffafcc)},
		&Character{mikuInks, mikuFrame}},
	{Teto, "Kasane Teto · crimson / brass",
		Palette{rgb(0x160c13), rgb(0x29151f), rgb(0x611e37), rgb(0xfff2f4), rgb(0xd2a5b3), rgb(0xff6183), rgb(0xffcf72), rgb(0xfadea3), rgb(0xff9eac)},
		&Character{tetoInks, tetoFrame}},
	{Kagamine, "Kagamine Rin & Len · gold / amber",
		Palette{rgb(0x141007), rgb(0x261d0c), rgb(0x544013), rgb(0xfffcf2), rgb(0xd5bc83), rgb(0xffed47), rgb(0xff9c32), rgb(0xfff8d3), rgb(0xffbb66)},
		&Character{kagamineInks, kagamineFrame}},
	{Gumi, "GUMI · lime / tangerine",
		Palette{rgb(0x08140e), rgb(0x11271c), rgb(0x28482b), rgb(0xf3ffef), rgb(0x9fc49c), rgb(0xb2fa42), rgb(0xff9b42), rgb(0x65f6a6), rgb(0xff96ba)},
		&Character{gumiInks, gumiFrame}},
	{Dark, "Midnight · dark",
		Palette{rgb(0x14131c), rgb(0x201f2c), rgb(0x393052), rgb(0xeeeaf7), rgb(0xa19ab7), rgb(0xbb99ff), rgb(0xff85c6), rgb(0x62dfbe), rgb(0xffc174)}, nil},
	{Light, "Daylight · light",
		Palette{rgb(0xfaf8ff), rgb(0xeeeaf6), rgb(0xe0d7ff), rgb(0x272237), rgb(0x665e7c), rgb(0x6630c1), rgb(0xa52373), rgb(0x087b5a), rgb(0xaa460c)}, nil},
	{Charm, "Candy · charm",
		Palette{rgb(0x13111b), rgb(0x211e2b), rgb(0x423052), rgb(0xf6efff), rgb(0xa89bb9), rgb(0xff80bf), rgb(0xf9dc5c), rgb(0x57e3b0), rgb(0xff9659)}, nil},
}

func All() []Definition { return slices.Clone(catalog) }
func Lookup(id ID) Definition {
	var fallback Definition
	for _, d := range catalog {
		if d.ID == Dark {
			fallback = d
		}
		if d.ID == id {
			return d
		}
	}
	return fallback
}
