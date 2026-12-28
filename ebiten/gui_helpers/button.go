package gui_helpers

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

// Button is a button image with a label on it, always the same size.
// It shows "selected" while the mouse is over it, "pressed" if it's marked as pressed
// (e.g. a completed level), and "normal" otherwise.
type Button struct {
	sprite    ebiten_sprite.EbitenSprite
	images    assets.ButtonImages
	label     string
	textScale float64
	textColor color.Color
	pressed   bool
	disabled  bool
}

func (b *Button) Contains(p image.Point) bool {
	return b.sprite.InBounds(p)
}

// SetDisabled only changes the look: it shows "pressed" and doesn't react to the mouse.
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
	switch {
	case b.disabled:
		b.sprite.Image = b.images.Pressed
	case b.Contains(image.Pt(ebiten.CursorPosition())):
		b.sprite.Image = b.images.Selected
	case b.pressed:
		b.sprite.Image = b.images.Pressed
	default:
		b.sprite.Image = b.images.Normal
	}
	b.sprite.Draw(screen)
	DrawTextCentered(screen, b.label, basicfont.Face7x13, b.textScale, b.sprite.GetRectangle(), b.textColor)
}
