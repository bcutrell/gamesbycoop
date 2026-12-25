package game

import (
	"fmt"
	"image/color"

	"jumponblocks/config"
	"jumponblocks/screens"
	"jumponblocks/sprites"
	"jumponblocks/ui"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"
)

type Game struct {
	state            GameState
	flashTimer       int
	coverScreen      *screens.CoverScreen
	charSelectScreen *screens.CharSelectScreen
	diffSelectScreen *screens.DifficultySelectScreen
	gameplayScreen   *screens.GameplayScreen
	gameOverScreen   *screens.GameOverScreen
	font             text.Face
	clickLock        bool
	bestScore        int
	wallet           float64
}

func NewGame() *Game {
	g := &Game{state: StateCover, wallet: 0.00} // Start with $0
	g.font = text.NewGoXFace(basicfont.Face7x13)

	// Set up gameplay screen first so we can reference it
	g.gameplayScreen = screens.NewGameplayScreen(func(score int) {
		if score > g.bestScore {
			g.bestScore = score
			g.coverScreen.SetBestScore(score)
		}
		g.wallet += float64(score) * 0.10 // $0.10 per point earned
		g.state = StateGameOver
		g.gameOverScreen.SetScore(score)
	})

	// Set up cover screen
	g.coverScreen = screens.NewCoverScreen(
		func() {
			// Play button
			if !g.clickLock {
				g.state = StateFlash
				g.flashTimer = FlashDuration
				g.clickLock = true
			}
		},
		func() {
			// Character select button
			if !g.clickLock {
				g.charSelectScreen.SetSelectedChar(g.coverScreen.GetSelectedCharacter())
				g.state = StateCharSelect
				g.clickLock = true
			}
		},
		func() {
			// Difficulty button
			if !g.clickLock {
				g.state = StateDifficultySelect
				g.clickLock = true
			}
		},
	)

	// Connect wallet to cover screen
	g.coverScreen.SetWallet(&g.wallet)

	// Set up character selection screen
	g.charSelectScreen = screens.NewCharSelectScreen(
		&g.wallet,
		func() {
			// Back button
			g.state = StateCover
		},
		func(charType sprites.CharacterType) {
			// Character selected
			g.gameplayScreen.SetCharacter(charType)
			g.coverScreen.SetSelectedCharacter(charType)
		},
	)

	// Set up difficulty selection screen
	g.diffSelectScreen = screens.NewDifficultySelectScreen(
		func() {
			// Back button
			g.state = StateCover
		},
		func(d config.Difficulty) {
			// Picking a difficulty also changes the screen size, so every screen
			// has to be laid out again.
			config.SetDifficulty(d)
			g.relayout()
			g.state = StateCover
		},
	)

	// Set up game over screen
	g.gameOverScreen = screens.NewGameOverScreen(
		func() {
			// Play again
			if !g.clickLock {
				g.state = StateFlash
				g.flashTimer = FlashDuration
				g.clickLock = true
			}
		},
		func() {
			// Back to menu
			if !g.clickLock {
				g.state = StateCover
				g.clickLock = true
			}
		},
	)

	return g
}

// relayout re-centres every screen and resizes the window after the logical
// screen size changes.
func (g *Game) relayout() {
	g.coverScreen.Relayout()
	g.diffSelectScreen.Relayout()
	g.gameOverScreen.Relayout()
	config.ApplyWindowSize()
}

func (g *Game) Update() error {
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		g.clickLock = false
	}

	switch g.state {
	case StateCover:
		g.coverScreen.Update()
	case StateCharSelect:
		g.charSelectScreen.Update()
	case StateDifficultySelect:
		g.diffSelectScreen.Update()
	case StateFlash:
		g.flashTimer--
		if g.flashTimer <= 0 {
			g.gameplayScreen.Reset()
			g.state = StatePlaying
		}
	case StatePlaying:
		g.gameplayScreen.Update()
	case StateGameOver:
		g.gameOverScreen.Update()
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	switch g.state {
	case StateCover:
		screen.Fill(ColorBackground)
		g.coverScreen.Draw(screen, g.font)
	case StateCharSelect:
		screen.Fill(ColorBackground)
		g.charSelectScreen.Draw(screen, g.font)
	case StateDifficultySelect:
		screen.Fill(ColorBackground)
		g.diffSelectScreen.Draw(screen, g.font)
	case StateFlash:
		screen.Fill(ColorFlashBg)
		// Show countdown: 3, 2, 1, Go!
		var msg string
		remaining := g.flashTimer
		if remaining > 135 { // 180-135 = first 45 frames
			msg = "3"
		} else if remaining > 90 { // 135-90 = next 45 frames
			msg = "2"
		} else if remaining > 45 { // 90-45 = next 45 frames
			msg = "1"
		} else { // last 45 frames
			msg = "Go!"
		}
		const countdownScale = 8.0
		w, h := ui.MeasureScaled(msg, g.font, countdownScale)
		ui.DrawTextScaled(screen, msg, g.font,
			float64(config.ScreenWidth)/2-w/2, float64(config.ScreenHeight)/2-h/2,
			countdownScale, color.White)

		// Remind the player what they picked while the countdown runs.
		s := config.CurrentSettings()
		sub := fmt.Sprintf("%s  -  %d pt/sec", s.Name, int(s.PointsPerSec))
		ui.DrawTextCentered(screen, sub, g.font,
			float64(config.ScreenWidth)/2, float64(config.ScreenHeight)/2+h/2+40, s.Color)
	case StatePlaying:
		screen.Fill(ColorBackground)
		g.gameplayScreen.Draw(screen)
		// Draw difficulty, score and earnings across the top
		s := g.gameplayScreen.Settings()
		score := g.gameplayScreen.GetScore()
		hud := fmt.Sprintf("%s   %d pts   $%.2f", s.Name, score, float64(score)*0.10)
		ui.DrawTextCentered(screen, hud, g.font, float64(config.ScreenWidth)/2, 35,
			color.RGBA{255, 215, 0, 255}) // Gold color
	case StateGameOver:
		screen.Fill(ColorFlashBg)
		g.gameOverScreen.Draw(screen, g.font)
		// Show best earnings
		bestEarnings := float64(g.bestScore) * 0.10
		bestMsg := fmt.Sprintf("Best: $%.2f", bestEarnings)
		ui.DrawTextCentered(screen, bestMsg, g.font, float64(config.ScreenWidth)/2, 375,
			color.RGBA{200, 200, 200, 255})
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return config.ScreenWidth, config.ScreenHeight
}
