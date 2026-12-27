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

func NewPlayButton(normal, pressed, icon *ebiten.Image) PlayButton {
	width := float64(normal.Bounds().Dx()) + 10
	centerX := float64(constants.ScreenWidth) - playButtonRightMargin - width/2
	normalWithIcon := drawIconOn(normal, icon)

	return PlayButton{
		sprite:       ebiten_sprite.NewFromCentralPointScaleImage(centerX, PoolYPlacement, normalWithIcon, width),
		normalImage:  normalWithIcon,
		pressedImage: drawIconOn(pressed, icon),
	}
}

func drawIconOn(background, icon *ebiten.Image) *ebiten.Image {
	var playIconPadding = 5.0
	bg, ic := background.Bounds(), icon.Bounds()

	result := ebiten.NewImage(bg.Dx(), bg.Dy())
	result.DrawImage(background, nil)

	scale := (float64(bg.Dy()) - 2*playIconPadding) / float64(ic.Dy())
	iconWidth := float64(ic.Dx()) * scale
	iconHeight := float64(ic.Dy()) * scale

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(
		(float64(bg.Dx())-iconWidth)/2,
		(float64(bg.Dy())-iconHeight)/2,
	)
	result.DrawImage(icon, op)
	return result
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
