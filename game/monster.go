package game

import (
	"canon-tower-defense/debug"
)

type HP int64
type Attack int64

// Side says which team a monster fights for. It decides the direction its rows advance.
type Side uint8

const (
	EnemySide Side = iota
	PlayerSide
)

// rowDirection: enemies come down towards row 0, the player team goes up.
func (s Side) rowDirection() BattleGroundRow {
	if s == PlayerSide {
		return 1
	}
	return -1
}

type MonsterTemplate struct {
	Name         string
	HealthPoints HP
	Attack       Attack
	Movement     BattleGroundMovement
	CostMoney    Money
	RewardMoney  Money
}

type Monster struct {
	Name              string
	Side              Side
	MaxLife           HP
	HealthPoints      HP
	Attack            Attack
	MoneyReward       Money
	Movement          BattleGroundMovement
	CurrentColumn     BattleGroundColumn
	CurrentRow        BattleGroundRow
	CurrentVisibleRow BattleGroundRow
	hitHistory        map[Turn]MonsterHit
}

// newMonster builds a monster from a template. It is not on the battleground
// until Battleground.place puts it there.
func newMonster(side Side, m MonsterTemplate) *Monster {
	return &Monster{
		Name:         m.Name,
		Side:         side,
		MaxLife:      m.HealthPoints,
		HealthPoints: m.HealthPoints,
		Attack:       m.Attack,
		MoneyReward:  m.RewardMoney,
		Movement:     m.Movement,
		hitHistory:   make(map[Turn]MonsterHit),
	}
}

func (m *Monster) Position() Position {
	return Position{Row: m.CurrentRow, Column: m.CurrentColumn}
}

// setPosition is only called by the Battleground, to keep its map in sync.
func (m *Monster) setPosition(bg *Battleground, p Position) {
	m.CurrentRow = p.Row
	m.CurrentColumn = p.Column
	m.CurrentVisibleRow = bg.toVisibleRow(p.Row)
}

func (m *Monster) IsAlive() bool {
	return m.HealthPoints > 0
}

// Hit applies the attacker's damage and reports whether the monster was really hit.
// A monster that is not on the visible board yet, or was already hit this turn, takes no damage.
func (m *Monster) Hit(attacker *Monster, turn Turn) bool {
	if m.CurrentVisibleRow < 0 {
		debug.Printf("hitting not visible monster? name: %s, column: %d, row %d", m.Name, m.CurrentVisibleRow, m.CurrentRow)
		return false
	}

	if _, exists := m.hitHistory[turn]; exists {
		return false
	}
	damage := HP(attacker.Attack)
	m.HealthPoints -= damage
	m.hitHistory[turn] = MonsterHit{
		Damage: damage,
		Turn:   turn,
	}
	return true
}

type MonsterHit struct {
	Damage HP
	Turn   Turn
}

// Move asks the movement for the next position and goes there only if the cell is free.
// If it's taken (by an enemy or a team mate) the monster stays where it is.
// Returns whether the monster moved.
func (m *Monster) Move(bg *Battleground) bool {
	next := Position{
		Row:    m.Movement.nextRowPlacement(*m, bg),
		Column: m.Movement.nextColumnPlacement(*m, bg),
	}

	if next == m.Position() {
		return false
	}
	if err := bg.move(m, next); err != nil {
		debug.Printf("monster %s blocked at column %d row %d: %v", m.Name, m.CurrentColumn, m.CurrentRow, err)
		return false
	}
	debug.Printf("monster %s moved to column %d row %d", m.Name, m.CurrentColumn, m.CurrentRow)
	return true
}
