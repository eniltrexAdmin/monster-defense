package data

import "canon-tower-defense/game"

type HardcodedLevelGenerator struct{}

// Generate returns the level; levels not made yet return Level1.
func (lg HardcodedLevelGenerator) Generate(level int) (*game.Battleground, game.MonsterTeam, game.PlayerPool) {
	switch level {
	case 3:
		return Level3()
	case 2:
		return Level2()
	default:
		return Level1()
	}
}
