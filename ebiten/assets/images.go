package assets

import (
	"bytes"
	"image"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
)

const BuildingsScale float64 = 2

type Images struct {
	Buildings      *ebiten.Image
	World          WorldImages
	ShopIcons      ShopIcons
	Button         ButtonImages
	QuantityButton ButtonImages
	BackButton     ButtonImages
	BackArrow      *ebiten.Image
	Box            *ebiten.Image
}

type WorldImages struct {
	Map, Fog *ebiten.Image
	Levels   []*ebiten.Image
}

type ShopIcons struct {
	Money, Hp, Attack *ebiten.Image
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
		World: WorldImages{
			Map: DecodeImage(worldMap),
			Fog: DecodeImage(worldFog),
			Levels: []*ebiten.Image{
				DecodeImage(world1Levels),
				DecodeImage(world2Levels),
				DecodeImage(world3Levels),
				DecodeImage(world4Levels),
			},
		},
		ShopIcons: ShopIcons{
			Money:  DecodeImage(money),
			Hp:     DecodeImage(HpIcon),
			Attack: DecodeImage(SwordIcon),
		},
		Button: ButtonImages{
			Normal:   DecodeImage(buttonNormal),
			Pressed:  DecodeImage(buttonPressed),
			Selected: DecodeImage(buttonSelected),
		},
		QuantityButton: ButtonImages{
			Normal:   DecodeImage(QuantityButton),
			Pressed:  DecodeImage(QuantityButtonPressed),
			Selected: DecodeImage(QuantityButtonSelected),
		},
		BackButton: ButtonImages{
			Normal:   DecodeImage(buttonBackNormal),
			Pressed:  DecodeImage(buttonBackPressed),
			Selected: DecodeImage(buttonBackSelected),
		},
		BackArrow: DecodeImage(backArrow),
		Box:       DecodeImage(backgroundBox),
	}
}

func DecodeImage(data []byte) *ebiten.Image {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatal(err)
	}
	return ebiten.NewImageFromImage(img)
}
