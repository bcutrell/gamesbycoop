package screens

import (
	"fmt"
	"image/color"

	"jumponblocks/config"
	"jumponblocks/sprites"
	"jumponblocks/ui"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	ColorGrey     = color.RGBA{128, 128, 128, 255}
	ColorGold     = color.RGBA{255, 215, 0, 255}
	ColorSelected = color.RGBA{100, 200, 100, 255}
	ColorOwned    = color.RGBA{200, 200, 200, 255}
	// ColorDark reads well as secondary text on the sky-blue background.
	ColorDark = color.RGBA{25, 55, 75, 255}
)

// Character grid geometry.
const (
	gridCols   = 3
	cellWidth  = 220
	cellHeight = 250
	cellPad    = 15 // gap between cells
	gridTop    = 160
)

type CharacterInfo struct {
	CharType sprites.CharacterType
	Price    float64
	Owned    bool
	Image    *ebiten.Image
}

type CharSelectScreen struct {
	characters   []CharacterInfo
	selectedChar sprites.CharacterType
	backButton   *ui.Button
	onBack       func()
	onSelect     func(sprites.CharacterType)
	wallet       *float64 // Pointer to shared wallet
	clickLock    bool
}

func NewCharSelectScreen(wallet *float64, onBack func(), onSelect func(sprites.CharacterType)) *CharSelectScreen {
	cs := &CharSelectScreen{
		characters:   make([]CharacterInfo, int(sprites.CharacterCount)),
		selectedChar: sprites.CharacterSmiley,
		wallet:       wallet,
		onBack:       onBack,
		onSelect:     onSelect,
	}

	// Initialize characters with prices
	// Smiley is free, others cost money
	prices := []float64{0.00, 1.00, 2.50, 3.00, 4.50, 10.00}

	for i := sprites.CharacterType(0); i < sprites.CharacterCount; i++ {
		cs.characters[i] = CharacterInfo{
			CharType: i,
			Price:    prices[i],
			Owned:    prices[i] == 0, // Free characters start owned
			Image:    sprites.NewCharacter(i),
		}
	}

	// Back button
	cs.backButton = ui.NewButton(
		"Back",
		30, 30,
		110, 50,
		ColorButton,
		ColorButtonHover,
		ColorText,
	)
	cs.backButton.OnClick = func() {
		if !cs.clickLock {
			cs.clickLock = true
			if onBack != nil {
				onBack()
			}
		}
	}

	return cs
}

func (cs *CharSelectScreen) SetSelectedChar(charType sprites.CharacterType) {
	cs.selectedChar = charType
}

// cellAt returns the top-left corner of the i-th grid cell, centred for the
// current screen width.
func cellAt(i int) (float64, float64) {
	gridWidth := float64(gridCols * cellWidth)
	startX := (float64(config.ScreenWidth) - gridWidth) / 2

	col := i % gridCols
	row := i / gridCols

	return startX + float64(col*cellWidth), gridTop + float64(row*cellHeight)
}

func (cs *CharSelectScreen) Update() {
	if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		cs.clickLock = false
	}

	cs.backButton.Update()

	// Check for character clicks
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) && !cs.clickLock {
		mx, my := ebiten.CursorPosition()
		cs.handleCharacterClick(mx, my)
	}
}

func (cs *CharSelectScreen) handleCharacterClick(mx, my int) {
	for i := range cs.characters {
		x, y := cellAt(i)

		// Check if click is within this character's cell
		if float64(mx) >= x && float64(mx) < x+cellWidth-cellPad &&
			float64(my) >= y && float64(my) < y+cellHeight-cellPad {
			cs.clickLock = true
			char := &cs.characters[i]

			if char.Owned {
				// Select this character
				cs.selectedChar = char.CharType
				if cs.onSelect != nil {
					cs.onSelect(char.CharType)
				}
			} else if *cs.wallet >= char.Price {
				// Buy this character
				*cs.wallet -= char.Price
				char.Owned = true
				cs.selectedChar = char.CharType
				if cs.onSelect != nil {
					cs.onSelect(char.CharType)
				}
			}
			break
		}
	}
}

func (cs *CharSelectScreen) Draw(screen *ebiten.Image, face text.Face) {
	// Title
	ui.DrawTextCenteredScaled(screen, "Select Character", face, float64(config.ScreenWidth)/2, 60, 3.0, ColorText)

	// Wallet display
	walletMsg := fmt.Sprintf("Wallet: $%.2f", *cs.wallet)
	ww, _ := ui.Measure(walletMsg, face)
	ui.DrawText(screen, walletMsg, face, float64(config.ScreenWidth)-ww-30, 40, ColorGold)

	// Draw character grid
	boxW := float64(cellWidth - cellPad)
	boxH := float64(cellHeight - cellPad)

	for i, char := range cs.characters {
		x, y := cellAt(i)

		// Draw cell background
		bgColor := color.RGBA{60, 60, 80, 255}
		if char.CharType == cs.selectedChar {
			bgColor = ColorSelected
		} else if char.Owned {
			bgColor = color.RGBA{80, 80, 100, 255}
		}
		vector.FillRect(screen, float32(x), float32(y), float32(boxW), float32(boxH), bgColor, false)

		// Draw character border
		borderColor := color.RGBA{100, 100, 120, 255}
		if char.CharType == cs.selectedChar {
			borderColor = ColorGold
		}
		vector.StrokeRect(screen, float32(x), float32(y), float32(boxW), float32(boxH), 2, borderColor, false)

		// Draw character image
		charW := char.Image.Bounds().Dx()
		op := &ebiten.DrawImageOptions{}
		const scale = 1.4
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(x+boxW/2-float64(charW)*scale/2, y+20)
		screen.DrawImage(char.Image, op)

		// Draw character name
		ui.DrawTextCentered(screen, sprites.CharacterNames[i], face, x+boxW/2, y+125, ColorText)

		// Draw price or "Owned" status
		var priceText string
		var priceColor color.Color

		if char.Owned {
			if char.CharType == cs.selectedChar {
				priceText = "Selected"
				priceColor = ColorGold
			} else {
				priceText = "Owned"
				priceColor = ColorOwned
			}
		} else {
			priceText = fmt.Sprintf("$%.2f", char.Price)
			if *cs.wallet >= char.Price {
				priceColor = ColorGold
			} else {
				priceColor = ColorGrey
			}
		}

		ui.DrawTextCentered(screen, priceText, face, x+boxW/2, y+165, priceColor)

		// Draw "Buy" hint for affordable unowned characters
		if !char.Owned && *cs.wallet >= char.Price {
			ui.DrawTextCentered(screen, "Click to Buy", face, x+boxW/2, y+200, ColorGold)
		}
	}

	// Back button
	cs.backButton.Draw(screen, face)
}
