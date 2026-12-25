package screens

import (
	"math"
	"testing"

	"jumponblocks/config"
)

// The difficulty table should get strictly harder: more points, faster blocks,
// and a wider screen at every step up.
func TestDifficultyTableIsMonotonic(t *testing.T) {
	for d := config.Difficulty(1); d < config.DifficultyCount; d++ {
		prev, cur := config.Of(d-1), config.Of(d)

		if cur.PointsPerSec <= prev.PointsPerSec {
			t.Errorf("%s: points/sec %v not above %s's %v", cur.Name, cur.PointsPerSec, prev.Name, prev.PointsPerSec)
		}
		if cur.Width <= prev.Width {
			t.Errorf("%s: width %d not wider than %s's %d", cur.Name, cur.Width, prev.Name, prev.Width)
		}
		if cur.BlockSpeed <= prev.BlockSpeed {
			t.Errorf("%s: block speed %v not faster than %s's %v", cur.Name, cur.BlockSpeed, prev.Name, prev.BlockSpeed)
		}
	}
}

// Each difficulty must actually award its advertised points per second.
func TestScoreRateMatchesDifficulty(t *testing.T) {
	const ticks = 30 // short enough that the player is still alive everywhere

	for d := config.Difficulty(0); d < config.DifficultyCount; d++ {
		config.SetDifficulty(d)
		s := config.CurrentSettings()

		gs := NewGameplayScreen(func(int) {})
		gs.Reset()
		for i := 0; i < ticks; i++ {
			gs.Update()
		}

		if gs.gameOver {
			t.Fatalf("%s: player died within %d ticks, test needs a shorter window", s.Name, ticks)
		}
		want := s.PointsPerSec * float64(ticks) / 60.0
		if math.Abs(gs.score-want) > 0.01 {
			t.Errorf("%s: scored %.2f after %d ticks, want %.2f", s.Name, gs.score, ticks, want)
		}
	}
}

// Blocks must fall at the difficulty's speed, and the play area must match its
// screen width.
func TestGameplayUsesDifficultyGeometry(t *testing.T) {
	for d := config.Difficulty(0); d < config.DifficultyCount; d++ {
		config.SetDifficulty(d)
		s := config.CurrentSettings()

		gs := NewGameplayScreen(func(int) {})
		gs.Reset()

		if gs.blockSpeed != s.BlockSpeed {
			t.Errorf("%s: block speed %v, want %v", s.Name, gs.blockSpeed, s.BlockSpeed)
		}
		for _, b := range gs.blocks {
			if b.X < spikeThickness || b.X+b.Width > float64(s.Width-spikeThickness) {
				t.Errorf("%s: block at x=%.0f is outside the %dpx play area", s.Name, b.X, s.Width)
			}
		}
	}
}

// Switching difficulty resizes the screen, so every menu has to re-centre.
func TestRelayoutFollowsScreenWidth(t *testing.T) {
	config.SetDifficulty(config.Normal)
	cover := NewCoverScreen(func() {}, func() {}, func() {})
	gameover := NewGameOverScreen(func() {}, func() {})
	diff := NewDifficultySelectScreen(func() {}, func(config.Difficulty) {})

	config.SetDifficulty(config.Extreme)
	cover.Relayout()
	gameover.Relayout()
	diff.Relayout()

	centerX := float64(config.ScreenWidth) / 2
	checks := []struct {
		name string
		x, w float64
	}{
		{"cover play button", cover.playButton.X, cover.playButton.Width},
		{"cover difficulty button", cover.difficultyBtn.X, cover.difficultyBtn.Width},
		{"game over play again", gameover.playAgainButton.X, gameover.playAgainButton.Width},
		{"difficulty first button", diff.buttons[0].X, diff.buttons[0].Width},
	}
	for _, c := range checks {
		if got := c.x + c.w/2; math.Abs(got-centerX) > 0.5 {
			t.Errorf("%s centred at %.1f, want %.1f", c.name, got, centerX)
		}
	}

	// The "Player" button hangs off the right edge, so it must move too.
	if right := cover.pickCharButton.X + cover.pickCharButton.Width; right > float64(config.ScreenWidth) {
		t.Errorf("player button runs off the right edge: %.0f > %d", right, config.ScreenWidth)
	}
}
