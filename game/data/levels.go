package data

import "canon-tower-defense/game"

func Level1() (*game.Battleground, game.MonsterTeam, game.PlayerPool) {
	const columns, rows, visibleRows = 5, 9, 5
	bg := game.NewBattleGround(columns, rows, visibleRows)
	enemies := game.NewEnemyTeam(bg)

	// one slime on the top visible row, middle column
	enemies.MustAddMonster(visibleRows-1, columns/2, SlimeTemplate())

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
	enemies.MustAddMonster(visibleRows-1, columns/2, MedusaTemplate())

	pool := game.NewPlayerPool()
	pool.AddMonsters(SlimeTemplate(), 10)

	return bg, enemies, pool
}

func Level3() (*game.Battleground, game.MonsterTeam, game.PlayerPool) {
	const columns, rows, visibleRows = 5, 19, 5
	bg := game.NewBattleGround(columns, rows, visibleRows)
	enemies := game.NewEnemyTeam(bg)

	enemies.MustAddMonster(visibleRows-1, columns/2, SlimeTemplate())
	enemies.MustAddMonster(visibleRows-1, 3, SlimeTemplate())
	enemies.MustAddMonster(visibleRows-1, 4, SlimeTemplate())

	enemies.MustAddMonster(visibleRows+2, columns/2, SlimeTemplate())
	enemies.MustAddMonster(visibleRows+3, columns/2, SlimeTemplate())
	enemies.MustAddMonster(visibleRows+4, columns/2, SlimeTemplate())
	enemies.MustAddMonster(visibleRows+5, columns/2, SlimeTemplate())
	enemies.MustAddMonster(visibleRows+6, columns/2, SlimeTemplate())
	enemies.MustAddMonster(visibleRows+7, columns/2, SlimeTemplate())
	enemies.MustAddMonster(visibleRows+8, columns/2, DjinnTemplate())

	pool := game.NewPlayerPool()
	pool.AddMonsters(SlimeTemplate(), 4)
	pool.AddMonsters(SamuraiTemplate(), 1)

	return bg, enemies, pool
}
