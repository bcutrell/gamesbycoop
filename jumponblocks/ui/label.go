package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Label struct {
	Text     string
	X, Y     float64
	Color    color.Color
	Centered bool
}

func (l *Label) Draw(screen *ebiten.Image, face text.Face) {
	if l.Centered {
		DrawTextCentered(screen, l.Text, face, l.X, l.Y, l.Color)
		return
	}
	DrawText(screen, l.Text, face, l.X, l.Y, l.Color)
}
