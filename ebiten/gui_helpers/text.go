package gui_helpers

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font"
)

// TextSize is the width and height (ascent + descent) of a text, unscaled.
func TextSize(face font.Face, s string) (width, height float64) {
	m := face.Metrics()
	return float64(font.MeasureString(face, s).Round()), float64((m.Ascent + m.Descent).Round())
}

// DrawTextCentered draws the text scaled and centred in the rectangle.
// text.DrawWithOptions puts the baseline at the origin, so we move it down by the ascent.
func DrawTextCentered(screen *ebiten.Image, s string, face font.Face, scale float64, rect image.Rectangle, clr color.Color) {
	width, height := TextSize(face, s)
	ascent := float64(face.Metrics().Ascent.Round())

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(
		float64(rect.Min.X)+(float64(rect.Dx())-width*scale)/2,
		float64(rect.Min.Y)+(float64(rect.Dy())-height*scale)/2+ascent*scale,
	)
	op.ColorScale.ScaleWithColor(clr)
	text.DrawWithOptions(screen, s, face, op)
}

// DrawTextLeft draws the text at the left of the rectangle, centred vertically.
func DrawTextLeft(screen *ebiten.Image, s string, face font.Face, scale float64, rect image.Rectangle, clr color.Color) {
	width, _ := TextSize(face, s)
	rect.Max.X = rect.Min.X + int(width*scale)
	DrawTextCentered(screen, s, face, scale, rect, clr)
}