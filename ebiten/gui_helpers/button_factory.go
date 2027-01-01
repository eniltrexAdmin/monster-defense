package gui_helpers

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	ButtonAspectRatio float64 = 3

	buttonTextScale   = 1.5
	quantityTextScale = 2.5

	BackButtonWidth  = 60.0
	BackButtonHeight = 42.0
	backIconWidth    = 12.0
)

var quantityTextColor = color.RGBA{R: 0x3e, G: 0x27, B: 0x31, A: 0xff}

type ButtonFactory struct {
	normal    assets.ButtonImages
	quantity  assets.ButtonImages
	back      assets.ButtonImages
	backArrow *ebiten.Image
}

func NewButtonFactory(normal, quantity, back assets.ButtonImages, backArrow *ebiten.Image) *ButtonFactory {
	return &ButtonFactory{
		normal:    normal,
		quantity:  quantity,
		back:      back,
		backArrow: backArrow,
	}
}

func (bf *ButtonFactory) NewButton(x, y float64, label string, width float64) *Button {
	return newLabelButton(x, y, width, bf.normal, label, buttonTextScale, color.White)
}

func (bf *ButtonFactory) NewQuantityButton(x, y float64, label string, width float64) *Button {
	return newLabelButton(x, y, width, bf.quantity, label, quantityTextScale, quantityTextColor)
}

func (bf *ButtonFactory) NewBackButton(x, y float64) *Button {
	return newIconButton(x, y, BackButtonWidth, bf.back, bf.backArrow, backIconWidth)
}

func newLabelButton(
	x, y, width float64, images assets.ButtonImages, label string, textScale float64, textColor color.Color,
) *Button {
	return &Button{
		sprite:    ebiten_sprite.NewFromTopLeftCornerScaleImage(x, y, images.Normal, width),
		images:    images,
		label:     label,
		textScale: textScale,
		textColor: textColor,
	}
}

func newIconButton(
	x, y, width float64, images assets.ButtonImages, icon *ebiten.Image, iconWidth float64,
) *Button {
	sprite := ebiten_sprite.NewFromTopLeftCornerScaleImage(x, y, images.Normal, width)
	area := sprite.GetRectangle()
	centerX, centerY := float64(area.Min.X+area.Max.X)/2, float64(area.Min.Y+area.Max.Y)/2
	return &Button{
		sprite: sprite,
		images: images,
		icon:   ebiten_sprite.NewFromCentralPointScaleImage(centerX, centerY, icon, iconWidth),
	}
}
