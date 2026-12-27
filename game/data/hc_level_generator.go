package data

import (
	"canon-tower-defense/game/battle"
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
