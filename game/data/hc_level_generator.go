package data

import (
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/campaign"
	"fmt"
)

const TotalLevels int = 8
const TotalWorlds int = 1

type HardcodedLevelGenerator struct{}

func Worlds() []campaign.World {
	return []campaign.World{
		campaign.NewWorld("Caves of Titania", 1, 8),
	}
}

func (lg HardcodedLevelGenerator) Generate(level campaign.Level) (*battle.Battleground, battle.MonsterTeam) {
	switch level.World().Number() {
	case 1:
		return lg.world1Level(level.Number())
	default:
		panic(fmt.Sprintf("world %d has no levels", level.World().Number()))
	}
}

func (lg HardcodedLevelGenerator) world1Level(levelNumber int) (*battle.Battleground, battle.MonsterTeam) {
	switch levelNumber {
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
