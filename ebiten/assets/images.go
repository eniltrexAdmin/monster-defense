package assets

import (
	"bytes"
	"image"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

type Images struct {
	Buildings *ebiten.Image
	Money     *ebiten.Image
}

func LoadImages() Images {
	return Images{
		Buildings: decodeImage(Buildings),
		Money:     decodeImage(money),
	}
}

func decodeImage(data []byte) *ebiten.Image {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	return ebiten.NewImageFromImage(img)
}
