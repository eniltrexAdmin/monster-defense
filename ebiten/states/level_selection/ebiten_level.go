package level_selection

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

// The button images are 96x32: scaled x2 they are 192x64.
const levelButtonScale float64 = 2
const levelHeightPadding float64 = 10
const levelTextScale float64 = 1.5

type Level struct {
	LevelNumber int
	sprite      ebiten_sprite.EbitenSprite
	images      assets.ButtonImages
	enabled     bool
	hover       bool
	completed   bool
}

func NewLevelSet(completedLevels []bool, images assets.ButtonImages) []*Level {
	var levels []*Level
	for levelNumber, completed := range completedLevels {
		levels = append(levels, NewEbitenLevel(levelNumber+1, completed, images))
	}
	return levels
}

func NewEbitenLevel(levelNumber int, completed bool, images assets.ButtonImages) *Level {
	width := float64(images.Normal.Bounds().Dx()) * levelButtonScale
	height := float64(images.Normal.Bounds().Dy()) * levelButtonScale

	// 10 levels per column.
	var posX float64 = 20
	row := levelNumber - 1
	if levelNumber > 10 {
		posX = 240
		row = levelNumber - 11
	}
	posY := 10 + float64(row)*(height+levelHeightPadding)

	return &Level{
		LevelNumber: levelNumber,
		sprite:      ebiten_sprite.NewEbitenSprite(posX, posY, width, height, images.Normal, levelButtonScale),
		images:      images,
		enabled:     true, // leaving enabled maybe for the future...yeah I know yagni.
		completed:   completed,
	}
}

func (l *Level) InBounds(x, y int) bool {
	return l.sprite.InBounds(x, y)
}

func (l *Level) Update(x, y int) {
	if !l.enabled {
		return
	}

	inBounds := l.InBounds(x, y)
	if inBounds && !l.hover {
		ebiten_sound.Play(ebiten_sound.HoverLevel)
	}
	l.hover = inBounds
	l.sprite.Image = l.currentImage()
}

// currentImage: hovering shows "selected", a completed level shows "pressed", otherwise "normal".
func (l *Level) currentImage() *ebiten.Image {
	switch {
	case l.hover:
		return l.images.Selected
	case l.completed:
		return l.images.Pressed
	default:
		return l.images.Normal
	}
}

func (l *Level) Draw(screen *ebiten.Image) {
	l.sprite.Draw(screen)
	label := fmt.Sprintf("LEVEL %d", l.LevelNumber)
	gui_helpers.DrawTextCentered(screen, label, basicfont.Face7x13, levelTextScale, l.sprite.GetRectangle(), color.White)
}
