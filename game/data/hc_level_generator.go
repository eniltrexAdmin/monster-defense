package data

import (
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/monster"
)

const TotalLevels int = 5

type HardcodedLevelGenerator struct{}

// Generate returns the level; levels not made yet return Level1.
func (lg HardcodedLevelGenerator) Generate(level int) (*battle.Battleground, battle.MonsterTeam) {
	switch level {
	case 5:
		return Level5()
	case 4:
		return Level4()
	case 3:
		return Level3()
	case 2:
		return Level2()
	default:
		return Level1()
	}
}

func (lg HardcodedLevelGenerator) DefaultMovement(t monster.Template, bg *battle.Battleground) battle.BattleGroundMovement {
	return defaultMovement(t, bg)
}

func defaultMovement(t monster.Template, bg *battle.Battleground) battle.BattleGroundMovement {
	switch t.Name {
	case Oni, OwlBear, Tengu:
		return battle.NewZigZagMovement(1, "right", 0, bg.Columns-1, bg)
	case Dragon:
		return battle.NewStraightMovement(2)
	default:
		return battle.NewStraightMovement(1)
	}
}
