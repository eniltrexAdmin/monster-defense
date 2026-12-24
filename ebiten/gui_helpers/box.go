package gui_helpers

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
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
	image *ebiten.Image
	Rect  image.Rectangle
}

const boxBorder = 16
const boxScale = 1

type BoxFactory struct {
	Image  *ebiten.Image
	Border int
	Scale  float64
}

func NewBoxFactory(img *ebiten.Image) *BoxFactory {
	var frame = img.SubImage(image.Rect(12, 12, 84, 84)).(*ebiten.Image)
	return &BoxFactory{
		Image:  frame,
		Border: boxBorder,
		Scale:  boxScale,
	}
}

func (bf *BoxFactory) NewBox(rect image.Rectangle) Box {
	baked := ebiten.NewImage(rect.Dx(), rect.Dy())

	src := bf.Image.Bounds()
	srcX := [4]int{src.Min.X, src.Min.X + bf.Border, src.Max.X - bf.Border, src.Max.X}
	srcY := [4]int{src.Min.Y, src.Min.Y + bf.Border, src.Max.Y - bf.Border, src.Max.Y}

	// In the baked image, positions start at 0,0 (not at rect.Min).
	frame := int(float64(bf.Border) * bf.Scale)
	dstX := [4]int{0, frame, rect.Dx() - frame, rect.Dx()}
	dstY := [4]int{0, frame, rect.Dy() - frame, rect.Dy()}

	for row := 0; row < 3; row++ {
		for column := 0; column < 3; column++ {
			piece := image.Rect(srcX[column], srcY[row], srcX[column+1], srcY[row+1])
			area := image.Rect(dstX[column], dstY[row], dstX[column+1], dstY[row+1])
			if piece.Empty() || area.Empty() {
				continue
			}
			tile(baked, bf.Image.SubImage(piece).(*ebiten.Image), area, bf.Scale)
		}
	}

	return Box{image: baked, Rect: rect}
}

// tile repeats the piece over the area. Drawing on a SubImage only paints inside it,
// so the last copies, which stick out of the area, are cut automatically.
// A corner area is exactly one piece big, so it's drawn once.
func tile(dst, piece *ebiten.Image, area image.Rectangle, scale float64) {
	target := dst.SubImage(area).(*ebiten.Image)
	width := float64(piece.Bounds().Dx()) * scale
	height := float64(piece.Bounds().Dy()) * scale

	for y := float64(area.Min.Y); y < float64(area.Max.Y); y += height {
		for x := float64(area.Min.X); x < float64(area.Max.X); x += width {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(x, y)
			target.DrawImage(piece, op)
		}
	}
}

func (b Box) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(b.Rect.Min.X), float64(b.Rect.Min.Y))
	screen.DrawImage(b.image, op)
}
