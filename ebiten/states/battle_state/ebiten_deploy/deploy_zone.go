package ebiten_deploy

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/game"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
)

// DeployYPlacement is where the canons used to be: the row right below the battleground.
const DeployYPlacement float64 = 550

// DeployZone is the row of squares (one per column) where the player will place monsters.
// For now it only draws them: deploying comes with the player action.
type DeployZone struct {
	areas []*deployArea
}

func NewDeployZone(bg *game.Battleground) DeployZone {
	columns := int(bg.Columns)
	availableWidth := float64(constants.ScreenWidth / columns)
	color := ebiten_sprite.RandomColor()

	areas := make([]*deployArea, 0, columns)
	for column := 0; column < columns; column++ {
		centerX := availableWidth*float64(column) + availableWidth/2
		da := newDeployAreaFromCentralPoint(centerX, DeployYPlacement, availableWidth-20, 60, color)
		areas = append(areas, &da)
	}
	return DeployZone{areas: areas}
}

func (dz *DeployZone) Draw(screen *ebiten.Image) {
	for _, area := range dz.areas {
		area.draw(screen)
	}
}

const (
	draggingStrokeWidth float32 = 3
	hoveredStrokeWidth  float32 = 5
)

// ColumnAt returns the column of the square under the point, if any.
func (dz *DeployZone) ColumnAt(x, y int) (game.BattleGroundColumn, bool) {
	for column, area := range dz.areas {
		if image.Pt(x, y).In(area.GetRectangle()) {
			return game.BattleGroundColumn(column), true
		}
	}
	return 0, false
}

// Highlight shows the squares thicker while dragging, and the hovered one the most.
func (dz *DeployZone) Highlight(x, y int, dragging bool) {
	for _, area := range dz.areas {
		switch {
		case !dragging:
			area.strokeWidth = idleStrokeWidth
		case image.Pt(x, y).In(area.GetRectangle()):
			area.strokeWidth = hoveredStrokeWidth
		default:
			area.strokeWidth = draggingStrokeWidth
		}
	}
}
