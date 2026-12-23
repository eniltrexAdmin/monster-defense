package assets

import (
	"bytes"
	"image"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const BuildingsScale float64 = 2

type Images struct {
	Buildings *ebiten.Image
	Money     *ebiten.Image
	Button    ButtonImages
	Box       *ebiten.Image
}

// ButtonImages are the three looks of a button.
type ButtonImages struct {
	Normal   *ebiten.Image
	Pressed  *ebiten.Image
	Selected *ebiten.Image
}

func LoadImages() Images {
	return Images{
		Buildings: DecodeImage(Buildings),
		Money:     DecodeImage(money),
		Button: ButtonImages{
			Normal:   DecodeImage(buttonNormal),
			Pressed:  DecodeImage(buttonPressed),
			Selected: DecodeImage(buttonSelected),
		},
		Box: DecodeImage(backgroundBox),
	}
}

func DecodeImage(data []byte) *ebiten.Image {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	return ebiten.NewImageFromImage(img)
}
