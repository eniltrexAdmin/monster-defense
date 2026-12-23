package gui_helpers

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

// The button images are 96x32: scaled x2 they are 192x64.
const buttonScale float64 = 2
const buttonTextScale float64 = 1.5

// Button is a button image with a label on it, always the same size.
// It shows "selected" while the mouse is over it, "pressed" if it's marked as pressed
// (e.g. a completed level), and "normal" otherwise.
type Button struct {
	sprite  ebiten_sprite.EbitenSprite
	images  assets.ButtonImages
	label   string
	pressed bool
}

// ButtonSize is the size of every button on screen, to lay them out before creating them.
func ButtonSize(images assets.ButtonImages) (width, height int) {
	b := images.Normal.Bounds()
	return int(float64(b.Dx()) * buttonScale), int(float64(b.Dy()) * buttonScale)
}

// NewButton places a button with its top left corner at x, y.
func NewButton(images assets.ButtonImages, x, y int, label string) *Button {
	width, height := ButtonSize(images)
	return &Button{
		sprite: ebiten_sprite.NewEbitenSprite(float64(x), float64(y), float64(width), float64(height), images.Normal, buttonScale),
		images: images,
		label:  label,
	}
}

func (b *Button) Contains(p image.Point) bool {
	return b.sprite.InBounds(p.X, p.Y)
}

func (b *Button) SetPressed(pressed bool) {
	b.pressed = pressed
}

// Draw picks the image: hovering wins over pressed, so a completed level still reacts to the mouse.
// Touch screens have no hover.
func (b *Button) Draw(screen *ebiten.Image) {
	switch {
	case b.Contains(image.Pt(ebiten.CursorPosition())):
		b.sprite.Image = b.images.Selected
	case b.pressed:
		b.sprite.Image = b.images.Pressed
	default:
		b.sprite.Image = b.images.Normal
	}
	b.sprite.Draw(screen)
	DrawTextCentered(screen, b.label, basicfont.Face7x13, buttonTextScale, b.sprite.GetRectangle(), color.White)
}
