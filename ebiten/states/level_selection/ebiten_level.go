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
	levelsTop          = titleBarHeight + 10
)

// Level is the button of one level: pressed when it's completed, and it plays a sound
// when the mouse comes over it.
type Level struct {
	level  campaign.Level
	button *gui_helpers.Button
	hover  bool
}

func NewLevelSet(session *campaign.Session, world campaign.World, bf *gui_helpers.ButtonFactory) []*Level {
	var levels []*Level
	for _, level := range world.Levels() {
		levels = append(levels, NewEbitenLevel(
			level, session.IsLevelCompleted(level), session.IsLevelUnlocked(level), bf))
	}
	return levels
}

func NewEbitenLevel(level campaign.Level, completed bool, unlocked bool, bf *gui_helpers.ButtonFactory) *Level {
	// Single column
	posX := constants.ScreenWidth/2 - levelButtonWidth/2
	row := level.Number() - 1
	posY := levelsTop + float64(row)*(levelButtonHeight+levelHeightPadding)

	button := bf.NewButton(posX, posY, fmt.Sprintf("LEVEL %d", level.Number()), levelButtonWidth)
	button.SetPressed(completed)
	button.SetDisabled(!unlocked)
	return &Level{
		level:  level,
		button: button,
	}
}

func (l *Level) IsSelectedBy(p image.Point) bool {
	return l.button.IsClicked(p)
}

// Update plays the hover sound when the mouse comes over the level.
func (l *Level) Update(p image.Point) {
	hover := l.IsSelectedBy(p)
	if hover && !l.hover {
		ebiten_sound.Play(ebiten_sound.HoverLevel)
	}
	l.hover = hover
}

func (l *Level) Draw(screen *ebiten.Image) {
	l.button.Draw(screen)
}
