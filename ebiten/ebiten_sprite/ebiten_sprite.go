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
) EbitenSprite {
	imgWidth := image.Bounds().Dx()
	imgHeight := image.Bounds().Dy()

	imageScale := expectedWidth / float64(imgWidth)

	newWidth := float64(imgWidth) * imageScale
	newHeight := float64(imgHeight) * imageScale

	posX := centralX - newWidth/2
	posY := centralY - newHeight/2

	return EbitenSprite{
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

func NewStaticFromCentralPoint(
	centralX, centralY float64,
	image *ebiten.Image,
) EbitenSprite {
	imgWidth := float64(image.Bounds().Dx())
	imgHeight := float64(image.Bounds().Dy())

	posX := centralX - imgWidth/2
	posY := centralY - imgHeight/2

	return EbitenSprite{
		PosX:       posX,
		PosY:       posY,
		width:      imgWidth,
		height:     imgHeight,
		Image:      image,
		imageScale: 1,
	}
}

func (b EbitenSprite) InBounds(xInt, yInt int) bool {
	x := float64(xInt)
	y := float64(yInt)
	return x >= b.PosX && x <= b.PosX+b.width && y >= b.PosY && y <= b.PosY+b.height
}

func (b EbitenSprite) GetRectangle() image.Rectangle {
	x := int(b.PosX)
	y := int(b.PosY)
	width := int(b.width)
	height := int(b.height)
	return image.Rect(x, y, x+width, y+height)
}

func (b EbitenSprite) Draw(screen *ebiten.Image) {
	if b.Image == nil {
		vector.DrawFilledRect(screen,
			float32(b.PosX),
			float32(b.PosY),
			float32(b.width),
			float32(b.height),
			color.White,
			false)
	} else {
		op := ebiten.DrawImageOptions{}
		op.GeoM.Scale(b.imageScale, b.imageScale)
		op.GeoM.Translate(b.PosX, b.PosY)
		screen.DrawImage(b.Image, &op)
	}
}

func (b EbitenSprite) DrawDebug(screen *ebiten.Image) {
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
