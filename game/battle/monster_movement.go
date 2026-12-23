package battle

import "fmt"

// BattleGroundMovement tells where a monster wants to go next.
// It only proposes a position: whether the monster can actually get there
// (the cell is free) is decided by Monster.Move. A movement may still look at
// bg.IsOccupied to propose something smarter (e.g. step aside when blocked).
type BattleGroundMovement interface {
	nextColumnPlacement(m Monster, bg *Battleground) BattleGroundColumn
	nextRowPlacement(m Monster, bg *Battleground) BattleGroundRow
}

// advanceRow moves the monster `speed` rows forward from the point of view of its side:
// enemies walk towards row 0, the player team walks towards the last row.
func advanceRow(m Monster, speed BattleGroundRow) BattleGroundRow {
	return m.CurrentRow + m.Side.rowDirection()*speed
}

// StraightMovement keeps the monster in its column and advances `Speed` rows each turn.
type StraightMovement struct {
	Speed BattleGroundRow
}

func NewStraightMovement(speed int) StraightMovement {
	if speed < 0 {
		panic(fmt.Sprintf("straight movement speed cant be negative: %d", speed))
	}
	return StraightMovement{Speed: BattleGroundRow(speed)}
}

func (sm StraightMovement) nextColumnPlacement(m Monster, bg *Battleground) BattleGroundColumn {
	return m.CurrentColumn
}

func (sm StraightMovement) nextRowPlacement(m Monster, bg *Battleground) BattleGroundRow {
	return advanceRow(m, sm.Speed)
}

// ZigZagMovement advances rows like StraightMovement and bounces between limitLeft and limitRight.
type ZigZagMovement struct {
	StraightMovement
	direction             string
	limitRight, limitLeft BattleGroundColumn
}

func NewZigZagMovement(
	speed int,
	direction string,
	limitLeft, limitRight BattleGroundColumn,
	bg *Battleground,
) *ZigZagMovement {
	// todo enum, but I hate enums in Go.
	if limitLeft < 0 {
		panic(fmt.Sprintf("zig zag movement cant go below 0"))
	}
	if limitRight > bg.Columns {
		panic(fmt.Sprintf("zig zag movement cant go above %d", bg.Columns))
	}
	if limitRight <= limitLeft {
		panic(fmt.Sprintf("zig zag movement invalid setting, from %d, to %d invalid", limitLeft, limitRight))
	}

	return &ZigZagMovement{
		StraightMovement: NewStraightMovement(speed),
		direction:        direction,
		limitRight:       limitRight,
		limitLeft:        limitLeft,
	}
}

// TODO we should start adding tests... (creator and this)

func (zzm *ZigZagMovement) nextColumnPlacement(m Monster, bg *Battleground) BattleGroundColumn {
	zzm.fixDirection(m, bg)

	if zzm.direction == "right" {
		return m.CurrentColumn + 1
	}
	return m.CurrentColumn - 1
}

func (zzm *ZigZagMovement) fixDirection(m Monster, bg *Battleground) {
	if m.CurrentColumn == 0 || m.CurrentColumn == zzm.limitLeft {
		zzm.direction = "right"
	}
	if m.CurrentColumn == bg.Columns-1 || m.CurrentColumn == zzm.limitRight {
		zzm.direction = "left"
	}
}
