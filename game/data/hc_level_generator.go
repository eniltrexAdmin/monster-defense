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

func (lg HardcodedLevelGenerator) DefaultMovement(t monster.Template) battle.MonsterMovement {
	return defaultMovement(t)
}

func defaultMovement(t monster.Template) battle.MonsterMovement {
	switch t.Name {
	case Oni, OwlBear, Tengu:
		return battle.NewZigZagMovement(1, "right", 0, 5)
	case Dragon:
		return battle.NewStraightMovement(2)
	default:
		return battle.NewStraightMovement(1)
	}
}
