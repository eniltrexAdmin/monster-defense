package data

import (
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/campaign"
	"fmt"
)

type HardcodedLevelGenerator struct{}

type levelBuilder func() (*battle.Battleground, battle.MonsterTeam)

func Worlds() []campaign.World {
	return []campaign.World{
		campaign.NewWorld("Caves of Titania", 1, len(world1Levels)),
	}
}

func (lg HardcodedLevelGenerator) Generate(level campaign.Level) (*battle.Battleground, battle.MonsterTeam) {
	switch level.World().Number() {
	case 1:
		return world1Levels[level.Number()-1]()
	default:
		panic(fmt.Sprintf("world %d has no levels", level.World().Number()))
	}
}
