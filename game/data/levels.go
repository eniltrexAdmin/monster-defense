package data

import "canon-tower-defense/game"

func Level1() (*game.Battleground, game.MonsterTeam, game.PlayerPool) {
	const columns, rows, visibleRows = 5, 9, 5
	bg := game.NewBattleGround(columns, rows, visibleRows)
	enemies := game.NewEnemyTeam(bg)

	// one slime on the top visible row, middle column
	if err := enemies.AddMonster(visibleRows-1, columns/2, SlimeTemplate()); err != nil {
		panic(err)
	}

	//available pool
	pool := game.NewPlayerPool()
	pool.AddMonsters(SlimeTemplate(), 1)

	return bg, enemies, pool
}

func Level2() (*game.Battleground, game.MonsterTeam, game.PlayerPool) {
	const columns, rows, visibleRows = 5, 9, 5
	bg := game.NewBattleGround(columns, rows, visibleRows)
	enemies := game.NewEnemyTeam(bg)

	// one medusa (6 HP) on the top visible row, middle column, going down
	if err := enemies.AddMonster(visibleRows-1, columns/2, MedusaTemplate()); err != nil {
		panic(err)
	}

	pool := game.NewPlayerPool()
	pool.AddMonsters(SlimeTemplate(), 10)

	return bg, enemies, pool
}
