package battle

import (
	"canon-tower-defense/debug"
	"canon-tower-defense/game/campaign"
	"canon-tower-defense/game/monster"
)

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

type Monster struct {
	Name              string
	Side              Side
	MaxLife           monster.HP
	HealthPoints      monster.HP
	Attack            monster.Attack
	MoneyReward       campaign.Money
	Movement          MonsterMovement
	CurrentPosition   Position
	CurrentVisibleRow BattleGroundRow
	hitHistory        map[Turn]MonsterHit
}

func newMonster(side Side, m monster.Template, mvmnt MonsterMovement) *Monster {
	return &Monster{
		Name:         m.Name,
		Side:         side,
		MaxLife:      m.HealthPoints,
		HealthPoints: m.HealthPoints,
		Attack:       m.Attack,
		Movement:     mvmnt,
		hitHistory:   make(map[Turn]MonsterHit),
	}
}

// setPosition is only called by the Battleground, to keep its map in sync.
func (m *Monster) setPosition(bg *Battleground, p Position) {
	m.CurrentPosition = p
	m.CurrentVisibleRow = bg.toVisibleRow(p.Row)
}

func (m *Monster) IsAlive() bool {
	return m.HealthPoints > 0
}

// Hit applies the attacker's damage and reports whether the monster was really hit.
// A monster that is not on the visible board yet, or was already hit this turn, takes no damage.
func (m *Monster) Hit(attacker *Monster, turn Turn) bool {
	if m.CurrentVisibleRow < 0 {
		return false
	}

	if _, exists := m.hitHistory[turn]; exists {
		return false
	}
	damage := monster.HP(attacker.Attack)
	m.HealthPoints -= damage
	m.hitHistory[turn] = MonsterHit{
		Damage: damage,
		Turn:   turn,
	}
	return true
}

type MonsterHit struct {
	Damage monster.HP
	Turn   Turn
}

// Move asks the movement for the next position and goes there only if the cell is free.
// If it's taken (by an enemy or a team mate) the monster stays where it is.
// Returns whether the monster moved.
func (m *Monster) Move(bg *Battleground) bool {
	next := m.Movement.nextPosition(*m, bg)
	if next == m.CurrentPosition {
		return false
	}
	if err := bg.move(m, next); err != nil {
		debug.Printf("monster %s blocked at column %d row %d: %v", m.Name, m.CurrentPosition.Column, m.CurrentPosition.Row, err)
		return false
	}
	debug.Printf("monster %s moved to column %d row %d", m.Name, m.CurrentPosition.Column, m.CurrentPosition.Row)
	return true
}
