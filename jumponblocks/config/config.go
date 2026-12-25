// Package config holds the screen dimensions and the difficulty table.
// It lives in its own package so that both the game loop and the screens can
// read the current screen size, which changes whenever the difficulty changes.
package config

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type Difficulty int

const (
	Easy Difficulty = iota
	Normal
	Hard
	Insane
	Extreme
	DifficultyCount
)

// Settings describes everything that changes between difficulties: how fast
// points come in, how much room the player gets, and how fast the blocks fall.
type Settings struct {
	Name          string
	PointsPerSec  float64
	Width         int
	Height        int
	BlockSpeed    float64 // fall speed at the start of a run
	SpeedRamp     float64 // extra fall speed added per second survived
	MaxBlockSpeed float64
	SpawnFrames   int     // frames between waves of new blocks
	SpawnCount    int     // blocks per wave, scaled so the wider screens stay fair
	MoveSpeed     float64 // run speed, nudged up so wide screens don't feel sluggish
	Color         color.RGBA
}

// Harder difficulties fall faster but get a wider screen to move around in.
var difficulties = [DifficultyCount]Settings{
	Easy: {
		Name: "EASY", PointsPerSec: 1,
		Width: 800, Height: 900,
		BlockSpeed: 1.5, SpeedRamp: 0.04, MaxBlockSpeed: 5.0,
		SpawnFrames: 70, SpawnCount: 2, MoveSpeed: 5.0,
		Color: color.RGBA{76, 175, 80, 255},
	},
	Normal: {
		Name: "NORMAL", PointsPerSec: 2,
		Width: 950, Height: 900,
		BlockSpeed: 2.2, SpeedRamp: 0.05, MaxBlockSpeed: 6.5,
		SpawnFrames: 55, SpawnCount: 2, MoveSpeed: 5.75,
		Color: color.RGBA{56, 142, 224, 255},
	},
	Hard: {
		Name: "HARD", PointsPerSec: 5,
		Width: 1100, Height: 900,
		BlockSpeed: 3.0, SpeedRamp: 0.06, MaxBlockSpeed: 8.0,
		SpawnFrames: 42, SpawnCount: 3, MoveSpeed: 6.5,
		Color: color.RGBA{240, 150, 40, 255},
	},
	Insane: {
		Name: "INSANE", PointsPerSec: 10,
		Width: 1250, Height: 900,
		BlockSpeed: 4.0, SpeedRamp: 0.08, MaxBlockSpeed: 10.0,
		SpawnFrames: 34, SpawnCount: 3, MoveSpeed: 7.25,
		Color: color.RGBA{220, 60, 60, 255},
	},
	Extreme: {
		Name: "EXTREME", PointsPerSec: 20,
		Width: 1450, Height: 900,
		BlockSpeed: 5.2, SpeedRamp: 0.10, MaxBlockSpeed: 12.5,
		SpawnFrames: 28, SpawnCount: 4, MoveSpeed: 8.0,
		Color: color.RGBA{160, 70, 210, 255},
	},
}

// ScreenWidth and ScreenHeight are the logical size of the game world. They are
// variables, not constants, because the screen widens with the difficulty.
var (
	ScreenWidth  = difficulties[Normal].Width
	ScreenHeight = difficulties[Normal].Height
)

var current = Normal

func Current() Difficulty { return current }

func CurrentSettings() Settings { return difficulties[current] }

func Of(d Difficulty) Settings { return difficulties[d] }

// SetDifficulty switches difficulty and resizes the logical screen to match.
// Callers must relayout any screen whose widgets were positioned from the old
// size.
func SetDifficulty(d Difficulty) {
	if d < 0 || d >= DifficultyCount {
		return
	}
	current = d
	ScreenWidth = difficulties[d].Width
	ScreenHeight = difficulties[d].Height
}

// ApplyWindowSize resizes the OS window to the logical screen, shrinking it (and
// letting ebiten scale the game down) if it would not fit on the monitor.
func ApplyWindowSize() {
	w, h := float64(ScreenWidth), float64(ScreenHeight)

	scale := 1.0
	if m := ebiten.Monitor(); m != nil {
		if mw, mh := m.Size(); mw > 0 && mh > 0 {
			scale = math.Min(scale, float64(mw)*0.92/w)
			scale = math.Min(scale, float64(mh)*0.88/h)
		}
	}

	ebiten.SetWindowSize(int(w*scale), int(h*scale))
}
