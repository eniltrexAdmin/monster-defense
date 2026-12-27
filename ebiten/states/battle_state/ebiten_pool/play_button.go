package ebiten_pool

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	actionButtonMargin float64 = 20
	actionButtonWidth  float64 = 74

	actionButtonsYPlacement = float64(constants.ScreenWidth) - actionButtonMargin - actionButtonWidth/2

	// between the monsters' "xN" and the BACK button.
	cancelButtonY float64 = 700
)

// ActionButton ends the player's action: the turn plays out.
type ActionButton struct {
	sprite       *ebiten_sprite.EbitenSprite
	normalImage  *ebiten.Image
	pressedImage *ebiten.Image
}

func NewPlayButton(normal, pressed, icon *ebiten.Image) ActionButton {
	return newActionButton(actionButtonsYPlacement, PoolYPlacement, normal, pressed, icon)
}

func NewCancelButton(normal, pressed, icon *ebiten.Image) ActionButton {
	return newActionButton(actionButtonsYPlacement, cancelButtonY, normal, pressed, icon)
}

func newActionButton(centerX, centerY float64, normal, pressed, icon *ebiten.Image) ActionButton {
	normalWithIcon := drawIconOn(normal, icon)
	return ActionButton{
		sprite:       ebiten_sprite.NewFromCentralPointScaleImage(centerX, centerY, normalWithIcon, actionButtonWidth),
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

func (pb *ActionButton) Contains(p image.Point) bool {
	return pb.sprite.InBounds(p)
}

func (pb *ActionButton) SetPressed(pressed bool) {
	if pressed {
		pb.sprite.SetImage(pb.pressedImage)
	} else {
		pb.sprite.SetImage(pb.normalImage)
	}
}

func (pb *ActionButton) SetAutomaticPhase() {
	pb.sprite.SetImage(pb.pressedImage)
}

func (pb *ActionButton) SetPlayingPhase() {
	pb.sprite.SetImage(pb.normalImage)
}

func (pb *ActionButton) Draw(screen *ebiten.Image) {
	pb.sprite.Draw(screen)
}
