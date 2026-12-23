package battle

import "fmt"

const defaultBattleGroundSize BattleGroundColumn = 5

type BattleGroundColumn int8
type BattleGroundRow int64

const NoVisibleRow BattleGroundRow = -1

type Position struct {
	Row    BattleGroundRow
	Column BattleGroundColumn
}

// Battleground is shared by both teams (always use it as a pointer).
// It's the single place that knows which monster is in which cell.
type Battleground struct {
	Columns     BattleGroundColumn
	Rows        BattleGroundRow
	VisibleRows BattleGroundRow
	monsters    map[Position]*Monster
}

func NewBattleGround(columns, rows, visibleRows int) *Battleground {
	if visibleRows > rows {
		panic("visibleRows > rows")
	}
	if columns < 1 || rows < 1 || visibleRows < 1 {
		panic("battleground needs to exist in all dimensions!")
	}
	return &Battleground{
		Columns:     BattleGroundColumn(columns),
		Rows:        BattleGroundRow(rows),
		VisibleRows: BattleGroundRow(visibleRows),
		monsters:    make(map[Position]*Monster),
	}
}

// Positions only change through place, move and remove, so the map never gets out of sync.

func (bg *Battleground) IsOccupied(p Position) bool {
	_, taken := bg.monsters[p]
	return taken
}

// MonsterAt returns the monster in that cell (of any team), or nil.
func (bg *Battleground) MonsterAt(p Position) *Monster {
	return bg.monsters[p]
}

func (bg *Battleground) place(m *Monster, p Position) error {
	if bg.IsOccupied(p) {
		return fmt.Errorf("position row %d column %d is already occupied", p.Row, p.Column)
	}
	bg.monsters[p] = m
	m.setPosition(bg, p)
	return nil
}

func (bg *Battleground) move(m *Monster, to Position) error {
	from := m.Position()
	if bg.monsters[from] != m {
		return fmt.Errorf("monster %s is not at row %d column %d", m.Name, from.Row, from.Column)
	}
	if err := bg.place(m, to); err != nil {
		return err
	}
	delete(bg.monsters, from)
	return nil
}

func (bg *Battleground) remove(m *Monster) {
	p := m.Position()
	if bg.monsters[p] == m {
		delete(bg.monsters, p)
	}
}

// PlayerBaseRow is the row right below the board, where the player deploys monsters
// (the squares where the canons used to be). An enemy that reaches it wins the game.
const PlayerBaseRow BattleGroundRow = -1

// checkDeployPosition: monsters are deployed inside the board, and the player team
// can also deploy on its base row.
func (bg *Battleground) checkDeployPosition(side Side, p Position) error {
	if p.Column >= bg.Columns || p.Column < 0 {
		return fmt.Errorf("column %d out of bounds", p.Column)
	}
	if side == PlayerSide && p.Row == PlayerBaseRow {
		return nil
	}
	if p.Row >= bg.Rows || p.Row < 0 {
		return fmt.Errorf("row %d out of bounds", p.Row)
	}
	return nil
}

func (bg Battleground) toVisibleRow(gameRow BattleGroundRow) BattleGroundRow {
	visibleRow := bg.VisibleRows - gameRow - 1
	return visibleRow
}

func ToVisibleRow(visibleRows, gameRow BattleGroundRow) BattleGroundRow {
	visibleRow := visibleRows - gameRow - 1
	return visibleRow
}
