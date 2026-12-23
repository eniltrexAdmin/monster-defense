package level_selection

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/ebiten/gui_helpers"
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

const levelHeightPadding = 10

// Level is the button of one level: pressed when it's completed, and it plays a sound
// when the mouse comes over it.
type Level struct {
	LevelNumber int
	button      *gui_helpers.Button
	enabled     bool
	hover       bool
}

func NewLevelSet(completedLevels []bool, images assets.ButtonImages) []*Level {
	var levels []*Level
	for levelNumber, completed := range completedLevels {
		levels = append(levels, NewEbitenLevel(levelNumber+1, completed, images))
	}
	return levels
}

func NewEbitenLevel(levelNumber int, completed bool, images assets.ButtonImages) *Level {
	_, height := gui_helpers.ButtonSize(images)

	// 10 levels per column.
	posX := 20
	row := levelNumber - 1
	if levelNumber > 10 {
		posX = 240
		row = levelNumber - 11
	}
	posY := 10 + row*(height+levelHeightPadding)

	button := gui_helpers.NewButton(images, posX, posY, fmt.Sprintf("LEVEL %d", levelNumber))
	button.SetPressed(completed)

	return &Level{
		LevelNumber: levelNumber,
		button:      button,
		enabled:     true, // leaving enabled maybe for the future...yeah I know yagni.
	}
}

func (l *Level) InBounds(x, y int) bool {
	return l.button.Contains(image.Pt(x, y))
}

// Update plays the hover sound when the mouse comes over the level.
func (l *Level) Update(x, y int) {
	if !l.enabled {
		return
	}
	inBounds := l.InBounds(x, y)
	if inBounds && !l.hover {
		ebiten_sound.Play(ebiten_sound.HoverLevel)
	}
	l.hover = inBounds
}

func (l *Level) Draw(screen *ebiten.Image) {
	l.button.Draw(screen)
}
