package ebiten_pool

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"

	"github.com/hajimehoshi/ebiten/v2"
)

const playButtonRightMargin float64 = 20

// PlayButton ends the player's action: the turn plays out.
type PlayButton struct {
	sprite ebiten_sprite.EbitenSprite
}

func NewPlayButton(img *ebiten.Image) PlayButton {
	width := float64(img.Bounds().Dx())
	centerX := float64(constants.ScreenWidth) - playButtonRightMargin - width/2
	return PlayButton{
		sprite: ebiten_sprite.NewFromCentralPointScaleImage(centerX, PoolYPlacement, img, width),
	}
}

func (pb PlayButton) Contains(x, y int) bool {
	return pb.sprite.InBounds(x, y)
}

func (pb PlayButton) Draw(screen *ebiten.Image) {
	pb.sprite.Draw(screen)
}
