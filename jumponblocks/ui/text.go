package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// TextScale magnifies the 7x13 bitmap font so it stays readable on the larger
// screens. Everything that draws text goes through the helpers below so the
// whole UI scales together.
const TextScale = 2.0

// Measure returns the on-screen size of s once TextScale is applied.
func Measure(s string, face text.Face) (float64, float64) {
	w, h := text.Measure(s, face, 0)
	return w * TextScale, h * TextScale
}

// MeasureScaled returns the on-screen size of s at an explicit scale.
func MeasureScaled(s string, face text.Face, scale float64) (float64, float64) {
	w, h := text.Measure(s, face, 0)
	return w * scale, h * scale
}

// DrawText draws s with its top-left corner at (x, y).
func DrawText(dst *ebiten.Image, s string, face text.Face, x, y float64, clr color.Color) {
	DrawTextScaled(dst, s, face, x, y, TextScale, clr)
}

// DrawTextCentered draws s horizontally centered on x, with its top at y.
func DrawTextCentered(dst *ebiten.Image, s string, face text.Face, x, y float64, clr color.Color) {
	w, _ := Measure(s, face)
	DrawTextScaled(dst, s, face, x-w/2, y, TextScale, clr)
}

// DrawTextCenteredScaled draws s horizontally centered on x at an explicit scale.
func DrawTextCenteredScaled(dst *ebiten.Image, s string, face text.Face, x, y, scale float64, clr color.Color) {
	w, _ := MeasureScaled(s, face, scale)
	DrawTextScaled(dst, s, face, x-w/2, y, scale, clr)
}

// DrawTextScaled draws s at an explicit scale, top-left anchored at (x, y).
func DrawTextScaled(dst *ebiten.Image, s string, face text.Face, x, y, scale float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, face, op)
}
