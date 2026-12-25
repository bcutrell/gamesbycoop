package screens

import (
	"math/rand"

	"jumponblocks/config"
	"jumponblocks/sprites"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	gravity        = 0.5
	jumpVelocity   = -12.0
	blockWidth     = 100
	blockHeight    = 20
	spikeThickness = 15
)

// startingBlockLifetime is how many seconds the starting platform sticks around
// if the player never jumps off it. Measured in time, not score, so every
// difficulty gets the same grace period.
const startingBlockLifetime = 5.0

type Player struct {
	X, Y     float64
	VelX     float64
	VelY     float64
	Width    float64
	Height   float64
	OnGround bool
}

type Block struct {
	X, Y       float64
	Width      float64
	Height     float64
	VelY       float64
	IsStarting bool // True if this is the starting block
}

type GameplayScreen struct {
	player              *Player
	blocks              []*Block
	blockImage          *ebiten.Image
	character           *ebiten.Image
	characterType       sprites.CharacterType
	settings            config.Settings
	score               float64
	elapsed             float64 // seconds survived, drives the speed ramp
	spawnTimer          int
	blockSpeed          float64
	gameOver            bool
	onGameOver          func(score int)
	startingBlockActive bool // Whether starting block is still present
	wasOnStartingBlock  bool // Track if player was on starting block
}

func NewGameplayScreen(onGameOver func(score int)) *GameplayScreen {
	gs := &GameplayScreen{
		blocks:        make([]*Block, 0),
		blockImage:    sprites.NewBlock(blockWidth, blockHeight),
		character:     sprites.NewSmileyFace(),
		characterType: sprites.CharacterSmiley,
		settings:      config.CurrentSettings(),
		onGameOver:    onGameOver,
	}
	gs.blockSpeed = gs.settings.BlockSpeed

	gs.spawnInitialBlocks()

	return gs
}

func (gs *GameplayScreen) SetCharacter(charType sprites.CharacterType) {
	gs.characterType = charType
	gs.character = sprites.NewCharacter(charType)
}

func (gs *GameplayScreen) spawnInitialBlocks() {
	// Create starting platform in the middle-bottom area
	startBlockY := float64(config.ScreenHeight) - 200
	startBlockX := float64(config.ScreenWidth)/2 - blockWidth/2

	gs.blocks = append(gs.blocks, &Block{
		X:          startBlockX,
		Y:          startBlockY,
		Width:      blockWidth,
		Height:     blockHeight,
		VelY:       0, // Starting block doesn't move initially
		IsStarting: true,
	})

	// Place player ON the starting block
	gs.player = &Player{
		X:        startBlockX + blockWidth/2 - 30,
		Y:        startBlockY - 60, // On top of block
		Width:    60,
		Height:   60,
		OnGround: true,
	}

	gs.startingBlockActive = true
	gs.wasOnStartingBlock = true

	// Spawn additional blocks at various heights for jumping. X is a fraction of
	// the playable width so the spread scales with the difficulty's screen size.
	playLeft := float64(spikeThickness)
	playWidth := float64(config.ScreenWidth) - 2*spikeThickness - blockWidth
	blockPositions := []struct{ frac, dy float64 }{
		{0.05, -120},
		{0.85, -80},
		{0.45, -200},
		{0.20, -290},
		{0.70, -370},
		{0.35, -460},
		{0.90, -550},
	}

	for _, pos := range blockPositions {
		y := startBlockY + pos.dy
		if y < float64(spikeThickness) {
			continue
		}
		gs.blocks = append(gs.blocks, &Block{
			X:      playLeft + pos.frac*playWidth,
			Y:      y,
			Width:  blockWidth,
			Height: blockHeight,
			VelY:   gs.blockSpeed,
		})
	}
}

func (gs *GameplayScreen) Reset() {
	gs.blocks = make([]*Block, 0)
	// Pick up the difficulty chosen on the menu, along with its screen size.
	gs.settings = config.CurrentSettings()
	gs.score = 0
	gs.elapsed = 0
	gs.spawnTimer = 0
	gs.blockSpeed = gs.settings.BlockSpeed
	gs.gameOver = false
	gs.startingBlockActive = false
	gs.wasOnStartingBlock = false
	// Refresh character in case it changed
	gs.character = sprites.NewCharacter(gs.characterType)

	gs.spawnInitialBlocks()
}

func (gs *GameplayScreen) removeStartingBlock() {
	if !gs.startingBlockActive {
		return
	}
	newBlocks := make([]*Block, 0, len(gs.blocks))
	for _, b := range gs.blocks {
		if !b.IsStarting {
			newBlocks = append(newBlocks, b)
		}
	}
	gs.blocks = newBlocks
	gs.startingBlockActive = false
}

// spawnWave drops a row of blocks, one per lane, so a wide screen gets the same
// landing-spot density as a narrow one.
func (gs *GameplayScreen) spawnWave() {
	lanes := gs.settings.SpawnCount
	if lanes < 1 {
		lanes = 1
	}
	playWidth := float64(config.ScreenWidth) - 2*spikeThickness - blockWidth
	laneWidth := playWidth / float64(lanes)

	for i := 0; i < lanes; i++ {
		x := float64(spikeThickness) + float64(i)*laneWidth + rand.Float64()*laneWidth
		gs.blocks = append(gs.blocks, &Block{
			X:      x,
			Y:      -blockHeight,
			Width:  blockWidth,
			Height: blockHeight,
			VelY:   gs.blockSpeed,
		})
	}
}

func (gs *GameplayScreen) Update() {
	if gs.gameOver {
		return
	}

	// Handle input
	gs.player.VelX = 0
	if ebiten.IsKeyPressed(ebiten.KeyLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		gs.player.VelX = -gs.settings.MoveSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		gs.player.VelX = gs.settings.MoveSpeed
	}
	if (ebiten.IsKeyPressed(ebiten.KeySpace) || ebiten.IsKeyPressed(ebiten.KeyUp) || ebiten.IsKeyPressed(ebiten.KeyW)) && gs.player.OnGround {
		gs.player.VelY = jumpVelocity
		gs.player.OnGround = false
	}

	// Apply gravity
	gs.player.VelY += gravity

	// Move player
	gs.player.X += gs.player.VelX
	gs.player.Y += gs.player.VelY

	// Update blocks
	gs.spawnTimer++
	if gs.spawnTimer >= gs.settings.SpawnFrames {
		gs.spawnWave()
		gs.spawnTimer = 0
	}

	// Move blocks and check for removal
	newBlocks := make([]*Block, 0, len(gs.blocks))
	for _, b := range gs.blocks {
		b.Y += b.VelY
		// Keep blocks that are still on screen
		if b.Y < float64(config.ScreenHeight)+blockHeight {
			newBlocks = append(newBlocks, b)
		}
	}
	gs.blocks = newBlocks

	// Check block collisions (landing on blocks)
	gs.player.OnGround = false
	onStartingBlock := false
	for _, b := range gs.blocks {
		if gs.checkBlockCollision(b) {
			gs.player.OnGround = true
			gs.player.VelY = b.VelY // Move with the block
			gs.player.Y = b.Y - gs.player.Height
			if b.IsStarting {
				onStartingBlock = true
			}
		}
	}

	// Check if player jumped off starting block OR the grace period ran out
	if gs.startingBlockActive {
		// Player was on starting block but isn't anymore (jumped off)
		if gs.wasOnStartingBlock && !onStartingBlock {
			gs.removeStartingBlock()
		}
		if gs.elapsed >= startingBlockLifetime {
			gs.removeStartingBlock()
		}
	}
	gs.wasOnStartingBlock = onStartingBlock

	// Check spike collisions (edges)
	if gs.checkSpikeCollision() {
		gs.gameOver = true
		if gs.onGameOver != nil {
			gs.onGameOver(int(gs.score))
		}
		return
	}

	// Update score and time survived (60 TPS)
	gs.elapsed += 1.0 / 60.0
	gs.score += gs.settings.PointsPerSec / 60.0

	// Gradually increase difficulty based on time survived
	gs.blockSpeed = min(gs.settings.BlockSpeed+gs.elapsed*gs.settings.SpeedRamp, gs.settings.MaxBlockSpeed)
}

func (gs *GameplayScreen) checkBlockCollision(b *Block) bool {
	// Check if player is falling onto the block from above
	playerBottom := gs.player.Y + gs.player.Height
	playerRight := gs.player.X + gs.player.Width
	blockRight := b.X + b.Width

	// Horizontal overlap
	if gs.player.X >= blockRight || playerRight <= b.X {
		return false
	}

	// Check if landing on top of block (falling down and near the top)
	if gs.player.VelY >= 0 && playerBottom >= b.Y && playerBottom <= b.Y+b.Height+gs.player.VelY {
		return true
	}

	return false
}

func (gs *GameplayScreen) checkSpikeCollision() bool {
	// Check all four edges
	playLeft := float64(spikeThickness)
	playRight := float64(config.ScreenWidth - spikeThickness)
	playTop := float64(spikeThickness)
	playBottom := float64(config.ScreenHeight - spikeThickness)

	// Player bounds
	playerRight := gs.player.X + gs.player.Width
	playerBottom := gs.player.Y + gs.player.Height

	// Left edge
	if gs.player.X < playLeft {
		return true
	}
	// Right edge
	if playerRight > playRight {
		return true
	}
	// Top edge
	if gs.player.Y < playTop {
		return true
	}
	// Bottom edge
	if playerBottom > playBottom {
		return true
	}

	return false
}

func (gs *GameplayScreen) Draw(screen *ebiten.Image) {
	// Draw blocks
	for _, b := range gs.blocks {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(b.X, b.Y)
		screen.DrawImage(gs.blockImage, op)
	}

	// Draw player (character)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(gs.player.X, gs.player.Y)
	screen.DrawImage(gs.character, op)

	// Draw spikes on top
	sprites.DrawSpikes(screen, config.ScreenWidth, config.ScreenHeight, spikeThickness)
}

func (gs *GameplayScreen) GetScore() int {
	return int(gs.score)
}

// Settings reports the difficulty the current run is using.
func (gs *GameplayScreen) Settings() config.Settings {
	return gs.settings
}
