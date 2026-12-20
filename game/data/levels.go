package data

import "canon-tower-defense/game"

func Level1() (*game.Battleground, game.MonsterTeam) {
	const columns, rows, visibleRows = 5, 9, 5
	bg := game.NewBattleGround(columns, rows, visibleRows)
	enemies := game.NewEnemyTeam(bg)

	// one slime on the top visible row, middle column
	if err := enemies.AddMonster(visibleRows-1, columns/2, SlimeTemplate()); err != nil {
		panic(err)
	}

	return bg, enemies
}
