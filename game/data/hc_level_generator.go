package data

import (
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/campaign"
)

const TotalLevels int = 8

type HardcodedLevelGenerator struct{}

// Generate returns the level; levels not made yet return Level1.
func (lg HardcodedLevelGenerator) Generate(level campaign.Level) (*battle.Battleground, battle.MonsterTeam) {
	switch level.Number() {
	case 8:
		return Level8()
	case 7:
		return Level7()
	case 6:
		return Level6()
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
