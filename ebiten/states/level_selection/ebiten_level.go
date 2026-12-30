package level_selection

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/game/campaign"
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	levelHeightPadding = 10
	levelButtonWidth   = 192.0                                            // almost half of the 450 screen
	levelButtonHeight  = levelButtonWidth / gui_helpers.ButtonAspectRatio // 64
)

// Level is the button of one level: pressed when it's completed, and it plays a sound
// when the mouse comes over it.
type Level struct {
	LevelNumber int
	button      *gui_helpers.Button
	enabled     bool
	hover       bool
}

func NewLevelSet(session *campaign.Session, bf *gui_helpers.ButtonFactory) []*Level {
	var levels []*Level
	for i := range session.CompletedLevels {
		number := i + 1
		levels = append(levels, NewEbitenLevel(
			number, session.IsLevelCompleted(number), session.IsLevelUnlocked(number), bf))
	}
	return levels
}

func NewEbitenLevel(levelNumber int, completed bool, unlocked bool, bf *gui_helpers.ButtonFactory) *Level {
	// Single column
	posX := constants.ScreenWidth/2 - levelButtonWidth/2
	row := levelNumber - 1
	posY := 10 + float64(row)*(levelButtonHeight+levelHeightPadding)

	button := bf.NewButton(posX, posY, fmt.Sprintf("LEVEL %d", levelNumber), levelButtonWidth)
	button.SetPressed(completed)
	button.SetDisabled(!unlocked)

	return &Level{
		LevelNumber: levelNumber,
		button:      button,
		enabled:     true, // leaving enabled maybe for the future...yeah I know yagni.
	}
}

func (l *Level) InBounds(p image.Point) bool {
	return l.button.Contains(p)
}

// Update plays the hover sound when the mouse comes over the level.
func (l *Level) Update(p image.Point) {
	if !l.enabled {
		return
	}
	inBounds := l.InBounds(p)
	if inBounds && !l.hover {
		ebiten_sound.Play(ebiten_sound.HoverLevel)
	}
	l.hover = inBounds
}

func (l *Level) Draw(screen *ebiten.Image) {
	l.button.Draw(screen)
}
