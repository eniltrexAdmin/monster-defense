package gui_helpers

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

const disabledAlpha = 0.6

// Button is a button image with a label on it, always the same size.
// It shows "selected" while the mouse is over it, "pressed" if it's marked as pressed
// (e.g. a completed level), and "normal" otherwise.
type Button struct {
	sprite    ebiten_sprite.EbitenSprite
	images    assets.ButtonImages
	icon      *ebiten_sprite.EbitenSprite // nil when it has a label
	label     string
	textScale float64
	textColor color.Color
	pressed   bool
	disabled  bool
}

func (b *Button) Contains(p image.Point) bool {
	return b.sprite.InBounds(p)
}

func (b *Button) IsClicked(p image.Point) bool {
	return !b.disabled && b.Contains(p)
}

func (b *Button) SetDisabled(disabled bool) {
	b.disabled = disabled
}

func (b *Button) SetPressed(pressed bool) {
	b.pressed = pressed
}

func (b *Button) Rect() image.Rectangle {
	return b.sprite.GetRectangle()
}

// Draw picks the image: hovering wins over pressed, so a completed level still reacts to the mouse.
// Touch screens have no hover.
func (b *Button) Draw(screen *ebiten.Image) {
	alpha := 1.0
	switch {
	case b.disabled:
		b.sprite.Image = b.images.Normal
		alpha = disabledAlpha
	case b.Contains(image.Pt(ebiten.CursorPosition())):
		b.sprite.Image = b.images.Selected
	case b.pressed:
		b.sprite.Image = b.images.Pressed
	default:
		b.sprite.Image = b.images.Normal
	}
	b.sprite.DrawWithFade(screen, float32(alpha))
	if b.icon != nil {
		b.icon.DrawWithFade(screen, float32(alpha))
		return
	}
	DrawTextCentered(screen, b.label, basicfont.Face7x13, b.textScale, b.sprite.GetRectangle(), fadeColor(b.textColor, alpha))
}

func fadeColor(c color.Color, alpha float64) color.Color {
	r, g, bl, a := c.RGBA()
	return color.RGBA64{
		R: uint16(float64(r) * alpha),
		G: uint16(float64(g) * alpha),
		B: uint16(float64(bl) * alpha),
		A: uint16(float64(a) * alpha),
	}
}
