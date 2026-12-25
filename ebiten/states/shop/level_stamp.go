package shop

import (
	"canon-tower-defense/ebiten/gui_helpers"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

const (
	stampWidth     = 100
	stampHeight    = 36
	stampLine      = 3 // thickness of the lines above and below
	stampTextScale = 1.7
	stampAngle     = -0.25 // radians, negative goes up to the right
)

var stampColor = color.RGBA{R: 230, G: 50, B: 50, A: 255}

func newLevelStamp(level int) *ebiten.Image {
	stamp := ebiten.NewImage(stampWidth, stampHeight)
	vector.DrawFilledRect(stamp, 0, 0, stampWidth, stampLine, stampColor, false)
	vector.DrawFilledRect(stamp, 0, stampHeight-stampLine, stampWidth, stampLine, stampColor, false)
	gui_helpers.DrawTextCentered(stamp, fmt.Sprintf("LEVEL %d", level),
		basicfont.Face7x13, stampTextScale, stamp.Bounds(), stampColor)
	return stamp
}

func drawStamp(screen, stamp *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-stampWidth/2, -stampHeight/2) // rotate around its centre
	op.GeoM.Rotate(stampAngle)
	op.GeoM.Translate(x, y)
	screen.DrawImage(stamp, op)
}
