package data

import (
	"canon-tower-defense/game/battle"
)

func Level1() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 9, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	// one slime on the top visible row, middle column
	enemies.AddEnemy(visibleRows-1, columns/2, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 1)

	return bg, enemies
}

func Level2() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 9, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	// one medusa (6 HP) on the top visible row, middle column, going down
	enemies.AddEnemy(visibleRows-1, columns/2, MedusaTemplate(), defaultMovement(MedusaTemplate(), bg), 1)

	return bg, enemies
}

func Level3() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 19, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(visibleRows-1, columns/2, SlimeTemplate(), battle.NewStraightMovement(1), 1)
	enemies.AddEnemy(visibleRows-1, 3, SlimeTemplate(), battle.NewStraightMovement(1), 1)
	enemies.AddEnemy(visibleRows-1, 4, SlimeTemplate(), battle.NewStraightMovement(1), 1)

	enemies.AddEnemy(visibleRows+2, columns/2, SlimeTemplate(), battle.NewStraightMovement(1), 1)
	enemies.AddEnemy(visibleRows+3, columns/2, SlimeTemplate(), battle.NewStraightMovement(1), 1)
	enemies.AddEnemy(visibleRows+4, columns/2, SlimeTemplate(), battle.NewStraightMovement(1), 1)
	enemies.AddEnemy(visibleRows+5, columns/2, SlimeTemplate(), battle.NewStraightMovement(1), 1)
	enemies.AddEnemy(visibleRows+6, columns/2, SlimeTemplate(), battle.NewStraightMovement(1), 1)
	enemies.AddEnemy(visibleRows+7, columns/2, SlimeTemplate(), battle.NewStraightMovement(1), 1)
	enemies.AddEnemy(visibleRows+8, columns/2, DjinnTemplate(), battle.NewStraightMovement(1), 1)

	return bg, enemies
}

func Level4() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 6, 9, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	// one slime on the top visible row, middle column
	enemies.AddEnemy(visibleRows-1, columns/2, SlimeTemplate(), battle.NewStraightMovement(1), 1)

	return bg, enemies
}
