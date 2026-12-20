package ebiten_deploy

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"image/color"
)

const idleStrokeWidth float32 = 2

// deployArea is one square at the bottom where the player will place a monster.
type deployArea struct {
	PosX        float64
	PosY        float64
	width       float64
	height      float64
	color       color.Color
	strokeWidth float32
}

func newDeployAreaFromCentralPoint(posX, posY, width, height float64, color color.Color) deployArea {
	return deployArea{
		PosX:        posX - width/2,
		PosY:        posY - height/2,
		width:       width,
		height:      height,
		color:       color,
		strokeWidth: idleStrokeWidth,
	}
}

func (d *deployArea) GetRectangle() image.Rectangle {
	x := int(d.PosX)
	y := int(d.PosY)
	return image.Rect(x, y, x+int(d.width), y+int(d.height))
}

func (d *deployArea) draw(screen *ebiten.Image) {
	vector.StrokeRect(screen,
		float32(d.PosX),
		float32(d.PosY),
		float32(d.width),
		float32(d.height),
		d.strokeWidth,
		d.color,
		false,
	)
}
