package battle

import (
	"fmt"
	"math/rand"
)

type MonsterMovement interface {
	nextPosition(m Monster, bg *Battleground) Position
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

// nextPosition: enemies walk towards row 0, the player team towards the last row.
func (sm StraightMovement) nextPosition(m Monster, bg *Battleground) Position {
	next := m.CurrentPosition
	next.Row += m.Side.rowDirection() * sm.Speed
	return next
}

// ZigZagMovement advances rows like StraightMovement and bounces between limitLeft and limitRight.
type ZigZagMovement struct {
	StraightMovement
	direction             string
	limitRight, limitLeft BattleGroundColumn
}

func NewZigZagMovement(speed int, direction string, limitLeft, limitRight BattleGroundColumn) *ZigZagMovement {
	if limitLeft < 0 || limitRight <= limitLeft {
		panic(fmt.Sprintf("zig zag movement invalid limits: from %d to %d", limitLeft, limitRight))
	}
	return &ZigZagMovement{
		StraightMovement: NewStraightMovement(speed),
		direction:        direction,
		limitLeft:        limitLeft,
		limitRight:       limitRight,
	}
}

func (zzm *ZigZagMovement) nextPosition(m Monster, bg *Battleground) Position {
	zzm.fixDirection(m.CurrentPosition.Column)

	next := zzm.StraightMovement.nextPosition(m, bg)
	if zzm.direction == "right" {
		next.Column++
	} else {
		next.Column--
	}
	return next
}

// fixDirection turns around at the limits. A monster that starts outside them walks back in.
func (zzm *ZigZagMovement) fixDirection(column BattleGroundColumn) {
	if column <= zzm.limitLeft {
		zzm.direction = "right"
	}
	if column >= zzm.limitRight {
		zzm.direction = "left"
	}
}

type TeleportMovement struct {
	StraightMovement
}

func (tm TeleportMovement) nextPosition(m Monster, bg *Battleground) Position {
	next := tm.StraightMovement.nextPosition(m, bg)
	next.Column = BattleGroundColumn(rand.Intn(int(bg.Columns)))
	return next
}
