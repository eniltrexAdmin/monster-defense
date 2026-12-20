package data

import "canon-tower-defense/game"

type HardcodedLevelGenerator struct{}

// Generate returns Level1 for every level while the game is being refactored.
func (lg HardcodedLevelGenerator) Generate(level int) (*game.Battleground, game.MonsterTeam) {
	return Level1()
}
