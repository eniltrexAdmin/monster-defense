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
}

// ButtonImages are the three looks of a button.
type ButtonImages struct {
	Normal   *ebiten.Image
	Pressed  *ebiten.Image
	Selected *ebiten.Image
}

func LoadImages() Images {
	return Images{
		Buildings: decodeImage(Buildings),
		Money:     decodeImage(money),
		Button: ButtonImages{
			Normal:   decodeImage(buttonNormal),
			Pressed:  decodeImage(buttonPressed),
			Selected: decodeImage(buttonSelected),
		},
	}
}

func decodeImage(data []byte) *ebiten.Image {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	return ebiten.NewImageFromImage(img)
}
