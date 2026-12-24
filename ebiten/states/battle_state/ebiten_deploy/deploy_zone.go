package ebiten_deploy

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_background"
	"canon-tower-defense/game/battle"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// DeployYPlacement is where the canons used to be: the row right below the battleground.
const DeployYPlacement float64 = 550

var (
	wallLeftRect   = image.Rect(38, 1060, 48, 1072)
	wallMiddleRect = image.Rect(48, 1060, 58, 1072)
	wallRightRect  = image.Rect(110, 1060, 122, 1072)

	leftWallRect  = image.Rect(38, 1072, 48, 1084)
	rightWallRect = image.Rect(110, 1072, 122, 1084)
)

var (
	// Placeholders: adjust to the real squares in buildings.png. Both must be the same size.
	deployAreaRect            = image.Rect(126, 1210, 160, 1250)
	deployAreaHighlightedRect = image.Rect(446, 1210, 480, 1250)
)

// deployGroundColor is the floor inside the fortress walls (#d7d3bd). desert version.
var deployGroundColor = color.RGBA{R: 0xd7, G: 0xd3, B: 0xbd, A: 0xff}

type DeployZone struct {
	constructedImage *ebiten.Image
	areas            []*deployArea
}

func NewDeployZone(bg *battle.Battleground, buildings *ebiten.Image) DeployZone {
	normal := buildings.SubImage(deployAreaRect).(*ebiten.Image)
	highlighted := buildings.SubImage(deployAreaHighlightedRect).(*ebiten.Image)

	columns := int(bg.Columns)
	columnWidth := float64(constants.ScreenWidth) / float64(columns)

	areas := make([]*deployArea, 0, columns)
	for column := 0; column < columns; column++ {
		centerX := columnWidth*float64(column) + columnWidth/2
		da := newDeployArea(centerX, DeployYPlacement, normal, highlighted)
		areas = append(areas, &da)
	}
	fullPicture := newWall(buildings)
	return DeployZone{constructedImage: fullPicture, areas: areas}
}

func newWall(buildings *ebiten.Image) *ebiten.Image {
	left := buildings.SubImage(wallLeftRect).(*ebiten.Image)
	middle := buildings.SubImage(wallMiddleRect).(*ebiten.Image)
	right := buildings.SubImage(wallRightRect).(*ebiten.Image)
	leftSide := buildings.SubImage(leftWallRect).(*ebiten.Image)
	rightSide := buildings.SubImage(rightWallRect).(*ebiten.Image)

	height := constants.ScreenHeight - int(ebiten_background.BattleGroundHeight)
	wall := ebiten.NewImage(constants.ScreenWidth, height)

	wall.Fill(deployGroundColor)

	middleWidth := float64(wallMiddleRect.Dx()) * assets.BuildingsScale
	for x := 0.0; x < constants.ScreenWidth; x += middleWidth {
		drawWallPiece(wall, middle, x, 0)
	}
	drawWallPiece(wall, left, 0, 0)
	rightX := constants.ScreenWidth - float64(wallRightRect.Dx())*assets.BuildingsScale
	drawWallPiece(wall, right, rightX, 0)

	topHeight := float64(wallMiddleRect.Dy()) * assets.BuildingsScale
	rightSideX := constants.ScreenWidth - float64(rightWallRect.Dx())*assets.BuildingsScale
	sideHeight := float64(leftWallRect.Dy()) * assets.BuildingsScale
	for y := topHeight; y < float64(height); y += sideHeight {
		drawWallPiece(wall, leftSide, 0, y)
		drawWallPiece(wall, rightSide, rightSideX, y)
	}
	return wall
}

func drawWallPiece(dst, piece *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(assets.BuildingsScale, assets.BuildingsScale)
	op.GeoM.Translate(x, y)
	dst.DrawImage(piece, op)
}

func (dz *DeployZone) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, ebiten_background.BattleGroundHeight)
	screen.DrawImage(dz.constructedImage, op)
	for _, area := range dz.areas {
		area.draw(screen)
	}
}

// ColumnAt returns the column of the square under the point, if any.
func (dz *DeployZone) ColumnAt(p image.Point) (battle.BattleGroundColumn, bool) {
	for column, area := range dz.areas {
		if p.In(area.GetRectangle()) {
			return battle.BattleGroundColumn(column), true
		}
	}
	return 0, false
}

func (dz *DeployZone) Highlight(p image.Point) {
	for _, area := range dz.areas {
		area.setHighlighted(p.In(area.GetRectangle()))
	}
}

func (dz *DeployZone) ClearHighlight() {
	for _, area := range dz.areas {
		area.setHighlighted(false)
	}
}
