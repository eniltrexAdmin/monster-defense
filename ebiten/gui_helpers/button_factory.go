package gui_helpers

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/ebiten_sprite"
)

const buttonTextScale float64 = 1.5
const ButtonAspectRatio float64 = 3

const backWidth = 120.0
const backHeight = backWidth / ButtonAspectRatio

type ButtonFactory struct {
	images assets.ButtonImages
}

func NewButtonFactory(images assets.ButtonImages) *ButtonFactory {
	return &ButtonFactory{
		images: images,
	}
}

// NewButton places a button with its top left corner at x, y.
func (bf *ButtonFactory) NewButton(x, y float64, label string, expectedWidth float64) *Button {
	return &Button{
		sprite: ebiten_sprite.NewFromTopLeftCornerScaleImage(x, y, bf.images.Normal, expectedWidth),
		images: bf.images,
		label:  label,
	}
}

func (bf *ButtonFactory) NewBackButton(x, y float64) *Button {
	return &Button{
		sprite: ebiten_sprite.NewFromTopLeftCornerScaleImage(x, y, bf.images.Normal, backWidth),
		images: bf.images,
		label:  "BACK",
	}
}
