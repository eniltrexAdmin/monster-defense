package ebiten_deploy

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// deployArea is one square at the bottom where the player will place a monster.
type deployArea struct {
	sprite      *ebiten_sprite.EbitenSprite
	normal      *ebiten.Image
	highlighted *ebiten.Image
}

func newDeployArea(centerX, centerY float64, normal, highlighted *ebiten.Image) deployArea {
	width := float64(normal.Bounds().Dx()) * assets.BuildingsScale
	return deployArea{
		sprite:      ebiten_sprite.NewFromCentralPointScaleImage(centerX, centerY, normal, width),
		normal:      normal,
		highlighted: highlighted,
	}
}

func (d *deployArea) GetRectangle() image.Rectangle {
	return d.sprite.GetRectangle()
}

func (d *deployArea) setHighlighted(highlighted bool) {
	if highlighted {
		d.sprite.SetImage(d.highlighted)
	} else {
		d.sprite.SetImage(d.normal)
	}
}

func (d *deployArea) draw(screen *ebiten.Image) {
	d.sprite.Draw(screen)
}
