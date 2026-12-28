package gui_helpers

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"image/color"
)

const buttonTextScale float64 = 1.5
const ButtonAspectRatio float64 = 3
const quantityTextScale float64 = 2.5

var quantityTextColor = color.RGBA{R: 0x3e, G: 0x27, B: 0x31, A: 0xff} // dark, to be seen on yellow

const backWidth = 120.0

type ButtonFactory struct {
	images    assets.ButtonImages
	textScale float64
	textColor color.Color
}

func NewButtonFactory(images assets.ButtonImages) *ButtonFactory {
	return &ButtonFactory{images: images, textScale: buttonTextScale, textColor: color.White}
}

func (bf *ButtonFactory) NewBackButton(x, y float64) *Button {
	return bf.NewButton(x, y, "BACK", backWidth)
}

// NewQuantityButtonFactory makes the small "-" and "+" buttons.
func NewQuantityButtonFactory(images assets.ButtonImages) *ButtonFactory {
	return &ButtonFactory{images: images, textScale: quantityTextScale, textColor: quantityTextColor}
}

// NewButton places a button with its top left corner at x, y.
func (bf *ButtonFactory) NewButton(x, y float64, label string, expectedWidth float64) *Button {
	return &Button{
		sprite:    ebiten_sprite.NewFromTopLeftCornerScaleImage(x, y, bf.images.Normal, expectedWidth),
		images:    bf.images,
		label:     label,
		textScale: bf.textScale,
		textColor: bf.textColor,
	}
}
