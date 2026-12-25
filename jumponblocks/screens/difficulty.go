package screens

import (
	"fmt"

	"jumponblocks/config"
	"jumponblocks/ui"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// speedWords describes how fast the blocks fall, in kid-readable terms.
var speedWords = [config.DifficultyCount]string{
	config.Easy:    "Blocks fall slowly",
	config.Normal:  "Blocks fall a bit faster",
	config.Hard:    "Blocks fall fast",
	config.Insane:  "Blocks fall really fast",
	config.Extreme: "Blocks fall SUPER fast",
}

// Difficulty list geometry.
const (
	rowTop       = 150
	rowStride    = 140
	captionScale = 1.5
)

type DifficultySelectScreen struct {
	buttons    []*ui.Button
	backButton *ui.Button
	onSelect   func(config.Difficulty)
	clickLock  bool
}

func NewDifficultySelectScreen(onBack func(), onSelect func(config.Difficulty)) *DifficultySelectScreen {
	ds := &DifficultySelectScreen{
		buttons:  make([]*ui.Button, config.DifficultyCount),
		onSelect: onSelect,
	}

	for i := config.Difficulty(0); i < config.DifficultyCount; i++ {
		s := config.Of(i)
		d := i // capture for the closure
		btn := ui.NewButton(s.Name, 0, 0, 300, 60, s.Color, lighten(s.Color), ColorText)
		btn.OnClick = func() {
			if ds.clickLock {
				return
			}
			ds.clickLock = true
			if ds.onSelect != nil {
				ds.onSelect(d)
			}
		}
		ds.buttons[i] = btn
	}

	ds.backButton = ui.NewButton("Back", 30, 30, 110, 50, ColorButton, ColorButtonHover, ColorText)
	ds.backButton.OnClick = func() {
		if ds.clickLock {
			return
		}
		ds.clickLock = true
		if onBack != nil {
			onBack()
		}
	}

	ds.Relayout()

	return ds
}

// Relayout centres the difficulty list for the current screen size. The column
// is sized to fit the narrowest difficulty (Easy), so it never overflows.
func (ds *DifficultySelectScreen) Relayout() {
	centerX := float64(config.ScreenWidth) / 2
	for i, b := range ds.buttons {
		b.X = centerX - b.Width/2
		b.Y = rowTop + float64(i)*rowStride
	}
}

func (ds *DifficultySelectScreen) Update() {
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		ds.clickLock = false
	}

	ds.backButton.Update()
	for _, b := range ds.buttons {
		b.Update()
	}
}

func (ds *DifficultySelectScreen) Draw(screen *ebiten.Image, face text.Face) {
	centerX := float64(config.ScreenWidth) / 2

	ui.DrawTextCenteredScaled(screen, "Pick a Difficulty", face, centerX, 60, 3.0, ColorText)

	for i, b := range ds.buttons {
		d := config.Difficulty(i)
		s := config.Of(d)

		// Highlight whichever difficulty is currently selected.
		if d == config.Current() {
			vector.StrokeRect(screen,
				float32(b.X-7), float32(b.Y-7),
				float32(b.Width+14), float32(b.Height+14),
				4, ColorGold, false)
		}

		b.Draw(screen, face)

		// Caption sits under the button so it can never run off a narrow screen.
		caption := fmt.Sprintf("%d pt/sec  -  %s", int(s.PointsPerSec), speedWords[d])
		ui.DrawTextCenteredScaled(screen, caption, face, centerX, b.Y+b.Height+12, captionScale, ColorDark)
	}

	// Footer explaining the screen-width payoff.
	ui.DrawTextCenteredScaled(screen, "Harder = faster blocks, but a wider screen to run around in",
		face, centerX, float64(config.ScreenHeight)-60, captionScale, ColorDark)

	ds.backButton.Draw(screen, face)
}
