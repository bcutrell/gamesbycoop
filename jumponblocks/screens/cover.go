package screens

import (
	"fmt"
	"image/color"

	"jumponblocks/config"
	"jumponblocks/sprites"
	"jumponblocks/ui"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

var (
	ColorText        = color.RGBA{255, 255, 255, 255}
	ColorButton      = color.RGBA{76, 175, 80, 255}
	ColorButtonHover = color.RGBA{102, 187, 106, 255}
)

// lighten is used to build a hover colour from a difficulty's own colour.
func lighten(c color.RGBA) color.RGBA {
	bump := func(v uint8) uint8 {
		n := int(v) + 40
		if n > 255 {
			n = 255
		}
		return uint8(n)
	}
	return color.RGBA{bump(c.R), bump(c.G), bump(c.B), c.A}
}

type CoverScreen struct {
	levelLabel     *ui.Label
	playButton     *ui.Button
	bestScoreLabel *ui.Label
	pickCharButton *ui.Button
	difficultyBtn  *ui.Button
	rateLabel      *ui.Label
	incomeLabel    *ui.Label
	character      *ebiten.Image
	selectedChar   sprites.CharacterType
	wallet         *float64
}

func NewCoverScreen(onPlay func(), onCharSelect func(), onDifficulty func()) *CoverScreen {
	cs := &CoverScreen{
		levelLabel:     &ui.Label{Text: "Level 1", Color: ColorText, Centered: true},
		bestScoreLabel: &ui.Label{Text: "Best: 0", Color: ColorText},
		rateLabel:      &ui.Label{Color: ColorDark, Centered: true},
		incomeLabel:    &ui.Label{Text: "$0.00", Color: ColorText, Centered: true},
		character:      sprites.NewSmileyFace(),
		selectedChar:   sprites.CharacterSmiley,
	}

	cs.playButton = ui.NewButton("PLAY", 0, 0, 200, 70, ColorButton, ColorButtonHover, ColorText)
	cs.pickCharButton = ui.NewButton("Player", 0, 0, 130, 45, ColorButton, ColorButtonHover, ColorText)
	cs.difficultyBtn = ui.NewButton("NORMAL", 0, 0, 220, 55, ColorButton, ColorButtonHover, ColorText)

	cs.playButton.OnClick = onPlay
	cs.pickCharButton.OnClick = onCharSelect
	cs.difficultyBtn.OnClick = onDifficulty

	cs.Relayout()

	return cs
}

// Relayout repositions everything for the current screen size. Call it whenever
// the difficulty (and therefore the screen width) changes.
func (cs *CoverScreen) Relayout() {
	centerX := float64(config.ScreenWidth) / 2
	h := float64(config.ScreenHeight)

	cs.levelLabel.X, cs.levelLabel.Y = centerX, 70

	cs.playButton.X = centerX - cs.playButton.Width/2
	cs.playButton.Y = 130

	cs.difficultyBtn.X = centerX - cs.difficultyBtn.Width/2
	cs.difficultyBtn.Y = 225

	cs.rateLabel.X, cs.rateLabel.Y = centerX, 300

	cs.bestScoreLabel.X, cs.bestScoreLabel.Y = 30, h-110

	cs.pickCharButton.X = float64(config.ScreenWidth) - cs.pickCharButton.Width - 30
	cs.pickCharButton.Y = h - 120

	cs.incomeLabel.X, cs.incomeLabel.Y = centerX, h-60

	cs.refreshDifficulty()
}

func (cs *CoverScreen) refreshDifficulty() {
	s := config.CurrentSettings()
	cs.difficultyBtn.Text = s.Name
	cs.difficultyBtn.Color = s.Color
	cs.difficultyBtn.HoverColor = lighten(s.Color)
	cs.rateLabel.Text = fmt.Sprintf("%d point%s per second", int(s.PointsPerSec), plural(int(s.PointsPerSec)))
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func (cs *CoverScreen) SetWallet(wallet *float64) {
	cs.wallet = wallet
}

func (cs *CoverScreen) SetBestScore(best int) {
	earnings := float64(best) * 0.10
	cs.bestScoreLabel.Text = fmt.Sprintf("Best: $%.2f", earnings)
}

func (cs *CoverScreen) SetSelectedCharacter(charType sprites.CharacterType) {
	cs.selectedChar = charType
	cs.character = sprites.NewCharacter(charType)
}

func (cs *CoverScreen) GetSelectedCharacter() sprites.CharacterType {
	return cs.selectedChar
}

func (cs *CoverScreen) Update() {
	cs.playButton.Update()
	cs.pickCharButton.Update()
	cs.difficultyBtn.Update()

	// Update income label from wallet
	if cs.wallet != nil {
		cs.incomeLabel.Text = fmt.Sprintf("$%.2f", *cs.wallet)
	}
}

func (cs *CoverScreen) Draw(screen *ebiten.Image, face text.Face) {
	cs.levelLabel.Draw(screen, face)
	cs.bestScoreLabel.Draw(screen, face)
	cs.pickCharButton.Draw(screen, face)
	cs.incomeLabel.Draw(screen, face)
	cs.playButton.Draw(screen, face)
	cs.difficultyBtn.Draw(screen, face)
	cs.rateLabel.Draw(screen, face)

	// Blow the character up so it fills the middle of the bigger screen.
	const charScale = 3.0
	charW := float64(cs.character.Bounds().Dx()) * charScale
	charH := float64(cs.character.Bounds().Dy()) * charScale
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(charScale, charScale)
	op.Filter = ebiten.FilterNearest
	op.GeoM.Translate(
		float64(config.ScreenWidth)/2-charW/2,
		float64(config.ScreenHeight)/2-charH/2+60,
	)
	screen.DrawImage(cs.character, op)
}
