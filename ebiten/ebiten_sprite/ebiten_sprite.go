package ebiten_sprite

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type EbitenSprite struct {
	PosX       float64
	PosY       float64
	width      float64
	height     float64
	Image      *ebiten.Image
	imageScale float64
}

func NewFromCentralPointScaleImage(
	centralX, centralY float64,
	image *ebiten.Image,
	expectedWidth float64,
) *EbitenSprite {
	imgWidth := image.Bounds().Dx()
	imgHeight := image.Bounds().Dy()

	imageScale := expectedWidth / float64(imgWidth)

	newWidth := float64(imgWidth) * imageScale
	newHeight := float64(imgHeight) * imageScale

	posX := centralX - newWidth/2
	posY := centralY - newHeight/2

	return &EbitenSprite{
		PosX:       posX,
		PosY:       posY,
		width:      newWidth,
		height:     newHeight,
		Image:      image,
		imageScale: imageScale,
	}
}

func NewFromTopLeftCornerScaleImage(
	TopLeftX, TopLeftY float64,
	image *ebiten.Image,
	expectedWidth float64,
) EbitenSprite {
	imgWidth := image.Bounds().Dx()
	imgHeight := image.Bounds().Dy()

	imageScale := expectedWidth / float64(imgWidth)

	newWidth := float64(imgWidth) * imageScale
	newHeight := float64(imgHeight) * imageScale

	return EbitenSprite{
		PosX:       TopLeftX,
		PosY:       TopLeftY,
		width:      newWidth,
		height:     newHeight,
		Image:      image,
		imageScale: imageScale,
	}
}

func (b *EbitenSprite) SetImage(img *ebiten.Image) {
	b.Image = img
	b.imageScale = b.width / float64(img.Bounds().Dx())
}

func (b *EbitenSprite) InBounds(p image.Point) bool {
	return p.In(b.GetRectangle())
}

func (b *EbitenSprite) GetRectangle() image.Rectangle {
	x := int(b.PosX)
	y := int(b.PosY)
	width := int(b.width)
	height := int(b.height)
	return image.Rect(x, y, x+width, y+height)
}

func (b *EbitenSprite) Draw(screen *ebiten.Image) {
	b.DrawWithFade(screen, 1)
}

func (b *EbitenSprite) DrawWithFade(screen *ebiten.Image, alpha float32) {
	if b.Image == nil {
		vector.DrawFilledRect(screen,
			float32(b.PosX),
			float32(b.PosY),
			float32(b.width),
			float32(b.height),
			color.White,
			false)
		return
	}
	op := ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(alpha)
	op.GeoM.Scale(b.imageScale, b.imageScale)
	op.GeoM.Translate(b.PosX, b.PosY)
	screen.DrawImage(b.Image, &op)
}

func (b *EbitenSprite) DrawDebug(screen *ebiten.Image) {
	if b.Image != nil {
		op := ebiten.DrawImageOptions{}
		op.GeoM.Scale(b.imageScale, b.imageScale)
		op.GeoM.Translate(b.PosX, b.PosY)
		screen.DrawImage(b.Image, &op)
	}

	vector.DrawFilledRect(screen,
		float32(b.PosX),
		float32(b.PosY),
		float32(b.width),
		float32(b.height),
		color.White,
		false)
}
