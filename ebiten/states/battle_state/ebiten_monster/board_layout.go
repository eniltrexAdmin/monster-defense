package ebiten_monster

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_background"
	"canon-tower-defense/game"
)

// BoardLayout turns battleground positions into screen coordinates.
type BoardLayout struct {
	tileWidth, tileHeight float64
}

func NewBoardLayout(bg *game.Battleground) BoardLayout {
	return BoardLayout{
		tileWidth:  float64(constants.ScreenWidth / int(bg.Columns)),
		tileHeight: float64(int(ebiten_background.BattleGroundHeight) / int(bg.VisibleRows)),
	}
}

// Center of the monster's cell. Rows above the visible board give a negative Y (off screen).
func (l BoardLayout) Center(m *game.Monster) ebiten_sprite.ScreenCoordinate {
	return ebiten_sprite.ScreenCoordinate{
		X: l.tileWidth*float64(m.CurrentColumn) + l.tileWidth/2,
		Y: l.tileHeight*float64(m.CurrentVisibleRow) + l.tileHeight/2,
	}
}
