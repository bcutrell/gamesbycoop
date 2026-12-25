package screens

import (
	"fmt"
	"image/color"

	"jumponblocks/config"
	"jumponblocks/ui"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type GameOverScreen struct {
	earnings        float64
	titleLabel      *ui.Label
	scoreLabel      *ui.Label
	earningsLabel   *ui.Label
	difficultyLabel *ui.Label
	playAgainButton *ui.Button
	menuButton      *ui.Button
}

func NewGameOverScreen(onPlayAgain, onMenu func()) *GameOverScreen {
	gos := &GameOverScreen{
		titleLabel:      &ui.Label{Text: "GAME OVER", Color: color.White, Centered: true},
		scoreLabel:      &ui.Label{Text: "Score: 0", Color: ColorText, Centered: true},
		earningsLabel:   &ui.Label{Text: "Earned: $0.00", Color: ColorGold, Centered: true},
		difficultyLabel: &ui.Label{Text: "", Color: ColorOwned, Centered: true},
	}

	gos.playAgainButton = ui.NewButton("PLAY AGAIN", 0, 0, 220, 60, ColorButton, ColorButtonHover, ColorText)
	gos.menuButton = ui.NewButton("MENU", 0, 0, 220, 60,
		color.RGBA{100, 100, 100, 255}, color.RGBA{130, 130, 130, 255}, ColorText)

	gos.playAgainButton.OnClick = onPlayAgain
	gos.menuButton.OnClick = onMenu

	gos.Relayout()

	return gos
}

// Relayout recentres the screen for the current screen size.
func (gos *GameOverScreen) Relayout() {
	centerX := float64(config.ScreenWidth) / 2

	gos.titleLabel.X, gos.titleLabel.Y = centerX, 150
	gos.difficultyLabel.X, gos.difficultyLabel.Y = centerX, 220
	gos.scoreLabel.X, gos.scoreLabel.Y = centerX, 280
	gos.earningsLabel.X, gos.earningsLabel.Y = centerX, 330

	gos.playAgainButton.X = centerX - gos.playAgainButton.Width/2
	gos.playAgainButton.Y = 420

	gos.menuButton.X = centerX - gos.menuButton.Width/2
	gos.menuButton.Y = 500
}

func (gos *GameOverScreen) SetScore(score int) {
	gos.earnings = float64(score) * 0.10
	s := config.CurrentSettings()
	gos.scoreLabel.Text = fmt.Sprintf("Score: %d", score)
	gos.earningsLabel.Text = fmt.Sprintf("Earned: $%.2f", gos.earnings)
	gos.difficultyLabel.Text = fmt.Sprintf("%s  -  %d pt/sec", s.Name, int(s.PointsPerSec))
	gos.difficultyLabel.Color = s.Color
}

func (gos *GameOverScreen) Update() {
	gos.playAgainButton.Update()
	gos.menuButton.Update()
}

func (gos *GameOverScreen) Draw(screen *ebiten.Image, face text.Face) {
	gos.titleLabel.Draw(screen, face)
	gos.difficultyLabel.Draw(screen, face)
	gos.scoreLabel.Draw(screen, face)
	gos.earningsLabel.Draw(screen, face)
	gos.playAgainButton.Draw(screen, face)
	gos.menuButton.Draw(screen, face)
}
