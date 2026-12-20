package ebiten_pool

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/gui_helpers"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
	"image"
	"image/color"
)

const playButtonWidth, playButtonHeight = 110, 50
const playButtonRightMargin = 20
const playLabelScale = 2

// PlayButton ends the player's action: the turn plays out.
type PlayButton struct {
	rect image.Rectangle
}

func NewPlayButton() PlayButton {
	x := constants.ScreenWidth - playButtonRightMargin - playButtonWidth
	y := int(PoolYPlacement) - playButtonHeight/2
	return PlayButton{rect: image.Rect(x, y, x+playButtonWidth, y+playButtonHeight)}
}

func (pb PlayButton) Contains(x, y int) bool {
	return image.Pt(x, y).In(pb.rect)
}

func (pb PlayButton) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(screen,
		float32(pb.rect.Min.X), float32(pb.rect.Min.Y),
		float32(pb.rect.Dx()), float32(pb.rect.Dy()),
		color.RGBA{R: 40, G: 140, B: 60, A: 255}, false)
	vector.StrokeRect(screen,
		float32(pb.rect.Min.X), float32(pb.rect.Min.Y),
		float32(pb.rect.Dx()), float32(pb.rect.Dy()),
		2, color.White, false)

	gui_helpers.DrawTextCentered(screen, "PLAY", basicfont.Face7x13, playLabelScale, pb.rect, color.White)
}
