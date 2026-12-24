package ebiten_pool

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

const playButtonRightMargin float64 = 20

// PlayButton ends the player's action: the turn plays out.
type PlayButton struct {
	sprite       *ebiten_sprite.EbitenSprite
	normalImage  *ebiten.Image
	pressedImage *ebiten.Image
}

func NewPlayButton(normal *ebiten.Image, pressed *ebiten.Image) PlayButton {
	width := float64(normal.Bounds().Dx())
	centerX := float64(constants.ScreenWidth) - playButtonRightMargin - width/2
	return PlayButton{
		sprite:       ebiten_sprite.NewFromCentralPointScaleImage(centerX, PoolYPlacement, normal, width),
		normalImage:  normal,
		pressedImage: pressed,
	}
}

func (pb *PlayButton) Contains(p image.Point) bool {
	return pb.sprite.InBounds(p)
}

func (pb *PlayButton) SetAutomaticPhase() {
	pb.sprite.SetImage(pb.pressedImage)
}

func (pb *PlayButton) SetPlayingPhase() {
	pb.sprite.SetImage(pb.normalImage)
}

func (pb *PlayButton) Draw(screen *ebiten.Image) {
	pb.sprite.Draw(screen)
}
