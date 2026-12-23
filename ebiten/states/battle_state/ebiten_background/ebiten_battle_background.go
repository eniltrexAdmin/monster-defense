package ebiten_background

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/game/battle"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

const BattleGroundHeight float64 = 500

// Where the tiles are inside buildings.png.
var (
	// floorRect is the green tile with sharp edges. It has a 2px transparent dot in the middle,
	// so the floor colour is painted under it.
	floorRect = image.Rect(384, 192, 448, 256)
	// The vertical path is a bar with rounded ends: its body repeats and the bottom cap closes it at row 0.
	pathBodyRect      = image.Rect(4, 110, 28, 142)
	pathBottomCapRect = image.Rect(4, 172, 28, 188)
)

var floorColor = color.RGBA{R: 132, G: 177, B: 77, A: 255}

// EbitenBattleGround is the floor with one path per column. It never changes during a battle,
// so it's drawn once into an image and Draw just copies that image.
type EbitenBattleGround struct {
	image *ebiten.Image
}

func NewEbitenBattleGround(bg *battle.Battleground, buildings *ebiten.Image) EbitenBattleGround {
	floor := buildings.SubImage(floorRect).(*ebiten.Image)
	pathBody := buildings.SubImage(pathBodyRect).(*ebiten.Image)
	pathBottomCap := buildings.SubImage(pathBottomCapRect).(*ebiten.Image)

	background := ebiten.NewImage(constants.ScreenWidth, int(BattleGroundHeight))
	background.Fill(floorColor)
	drawFloor(background, floor)

	columnWidth := float64(constants.ScreenWidth) / float64(bg.Columns)
	for column := 0; column < int(bg.Columns); column++ {
		centerX := columnWidth*float64(column) + columnWidth/2
		drawPath(background, pathBody, pathBottomCap, centerX, BattleGroundHeight)
	}

	return EbitenBattleGround{image: background}
}

// drawFloor repeats the floor tile over the whole image.
func drawFloor(dst, floor *ebiten.Image) {
	size := float64(floor.Bounds().Dx()) * assets.BuildingsScale
	for y := 0.0; y < float64(dst.Bounds().Dy()); y += size {
		for x := 0.0; x < float64(dst.Bounds().Dx()); x += size {
			drawTile(dst, floor, x, y)
		}
	}
}

// drawPath draws a vertical path centred on centerX: it ends with the bottom cap at bottomY (row 0)
// and goes up past the top of the image, so it looks like it continues off screen.
func drawPath(dst, body, bottomCap *ebiten.Image, centerX, bottomY float64) {
	width := float64(body.Bounds().Dx()) * assets.BuildingsScale
	x := centerX - width/2

	capHeight := float64(bottomCap.Bounds().Dy()) * assets.BuildingsScale
	capY := bottomY - capHeight
	drawTile(dst, bottomCap, x, capY)

	bodyHeight := float64(body.Bounds().Dy()) * assets.BuildingsScale
	for y := capY - bodyHeight; y > -bodyHeight; y -= bodyHeight {
		drawTile(dst, body, x, y)
	}
}

func drawTile(dst, tile *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(assets.BuildingsScale, assets.BuildingsScale)
	op.GeoM.Translate(x, y)
	dst.DrawImage(tile, op)
}

func (ebg *EbitenBattleGround) Draw(screen *ebiten.Image) {
	screen.DrawImage(ebg.image, &ebiten.DrawImageOptions{})
}
