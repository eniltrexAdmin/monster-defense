package gui_helpers

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font"
)

// Box draws a frame image at any size without deforming its corners (a "nine-slice"):
// the image is cut in 3x3 pieces by `border` pixels from each side. The corners are drawn
// as they are, the edges are stretched along one direction and the centre in both.
//
//	+---+-------+---+
//	| C |  top  | C |   C: corners, only scaled by `scale`
//	+---+-------+---+
//	| l | centre| r |   edges: stretched along the side
//	+---+-------+---+
//	| C |  bot  | C |   centre: stretched to fill
//	+---+-------+---+
type Box struct {
	image  *ebiten.Image
	border int     // size of the frame in the source image, in pixels
	scale  float64 // how much bigger the frame is drawn (keep it an integer for pixel art)
}

func NewBox(img *ebiten.Image, border int, scale float64) Box {
	return Box{image: img, border: border, scale: scale}
}

// Draw fills the rectangle with the box.
func (b Box) Draw(dst *ebiten.Image, rect image.Rectangle) {
	src := b.image.Bounds()
	// The 4 cut lines in the source image, on each axis.
	srcX := [4]int{src.Min.X, src.Min.X + b.border, src.Max.X - b.border, src.Max.X}
	srcY := [4]int{src.Min.Y, src.Min.Y + b.border, src.Max.Y - b.border, src.Max.Y}
	// Where those lines land on the destination: the frame keeps its (scaled) size.
	frame := float64(b.border) * b.scale
	dstX := [4]float64{float64(rect.Min.X), float64(rect.Min.X) + frame, float64(rect.Max.X) - frame, float64(rect.Max.X)}
	dstY := [4]float64{float64(rect.Min.Y), float64(rect.Min.Y) + frame, float64(rect.Max.Y) - frame, float64(rect.Max.Y)}

	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			piece := image.Rect(srcX[column], srcY[row], srcX[column+1], srcY[row+1])
			if piece.Empty() {
				continue
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(
				(dstX[column+1]-dstX[column])/float64(piece.Dx()),
				(dstY[row+1]-dstY[row])/float64(piece.Dy()),
			)
			op.GeoM.Translate(dstX[column], dstY[row])
			dst.DrawImage(b.image.SubImage(piece).(*ebiten.Image), op)
		}
	}
}

// DrawWithText draws the box and the text centred inside it.
func (b Box) DrawWithText(dst *ebiten.Image, rect image.Rectangle, s string, face font.Face, textScale float64, clr color.Color) {
	b.Draw(dst, rect)
	DrawTextCentered(dst, s, face, textScale, rect, clr)
}
