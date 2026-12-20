package game

import (
	"canon-tower-defense/debug"
)

type BattlegroundMovement uint8

type MonsterTemplate struct {
	Name            string
	HealthPoints    CanonDamage
	RowMovement     BattlegroundMovement
	LateralMovement LateralMovement
}

type Monster struct {
	Name              string
	MaxLife           CanonDamage
	HealthPoints      CanonDamage
	RowMovement       BattlegroundMovement
	lateralMovement   LateralMovement
	CurrentColumn     BattleGroundColumn
	CurrentRow        BattleGroundRow
	CurrentVisibleRow BattleGroundRow
	hitHistory        map[Turn]MonsterHit
}

func newMonsterInBattleGround(
	bg Battleground,
	column BattleGroundColumn,
	row BattleGroundRow,
	m MonsterTemplate,
) Monster {
	bg.checkIndexPosition(row, column)
	return Monster{
		Name:              m.Name,
		MaxLife:           m.HealthPoints,
		HealthPoints:      m.HealthPoints,
		RowMovement:       m.RowMovement,
		lateralMovement:   m.LateralMovement,
		CurrentColumn:     column,
		CurrentRow:        row,
		CurrentVisibleRow: bg.toVisibleRow(row),
		hitHistory:        make(map[Turn]MonsterHit),
	}
}

func (m *Monster) IsAlive() bool {
	return m.HealthPoints > 0
}

// Hit applies the canon damage and reports whether the monster was really hit.
// A monster that is not on the visible board yet, or was already hit this turn, takes no damage.
func (m *Monster) Hit(c *Canon, turn Turn) bool {
	if m.CurrentVisibleRow < 0 {
		debug.Printf("hitting not visible monster? name: %s, column: %d, row %d", m.Name, m.CurrentVisibleRow, m.CurrentRow)
		return false
	}

	if _, exists := m.hitHistory[turn]; exists {
		return false
	}
	// TODO I would like to check the column.
	m.HealthPoints -= c.Damage
	m.hitHistory[turn] = MonsterHit{
		Damage: c.Damage,
		Turn:   turn,
	}
	return true
}

type MonsterHit struct {
	Damage CanonDamage
	Turn   Turn
}

func (m *Monster) Move(bg Battleground) {
	m.CurrentRow = m.CurrentRow - BattleGroundRow(m.RowMovement)
	m.CurrentVisibleRow = ToVisibleRow(bg.VisibleRows, m.CurrentRow)
	debug.Printf("monster is in column: %d", m.CurrentColumn)
	m.CurrentColumn = m.lateralMovement.nextColumnPlacement(*m, bg)
	debug.Printf("monster moved to column: %d", m.CurrentColumn)
}
