// Package style defines the semantic colors shared by the editor and layers.
package style

import (
	"charm.land/lipgloss/v2"
	"image/color"
)

type Palette struct{ BG, Surface, Selected, FG, Muted, Primary, Accent, Success, Warning color.Color }

func PaletteFor(name string) Palette {
	c := lipgloss.Color
	switch name {
	case "miku":
		return Palette{c("#070e19"), c("#0c1c2b"), c("#10394a"), c("#e2faff"), c("#83acc2"), c("#38f6e6"), c("#ff71c3"), c("#6af7b4"), c("#ffafcc")}
	case "light":
		return Palette{c("#faf8ff"), c("#eeeaf6"), c("#e0d7ff"), c("#272237"), c("#665e7c"), c("#6630c1"), c("#a52373"), c("#087b5a"), c("#aa460c")}
	case "charm":
		return Palette{c("#13111b"), c("#211e2b"), c("#423052"), c("#f6efff"), c("#a89bb9"), c("#ff80bf"), c("#f9dc5c"), c("#57e3b0"), c("#ff9659")}
	default:
		return Palette{c("#14131c"), c("#201f2c"), c("#393052"), c("#eeeaf7"), c("#a19ab7"), c("#bb99ff"), c("#ff85c6"), c("#62dfbe"), c("#ffc174")}
	}
}
