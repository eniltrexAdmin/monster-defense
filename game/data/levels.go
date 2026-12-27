package data

import (
	"canon-tower-defense/game/battle"
)

func Level1() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 9, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(visibleRows-3, 2, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(visibleRows-2, 1, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(visibleRows-2, 3, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(visibleRows-1, 2, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)

	return bg, enemies
}

func Level2() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 15, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(visibleRows-2, 1, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(visibleRows-1, 1, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(visibleRows, 1, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(visibleRows, 2, SerpentFlyTemplate(), defaultMovement(SerpentFlyTemplate(), bg), 5)
	enemies.AddEnemy(visibleRows+1, 3, SerpentFlyTemplate(), defaultMovement(SerpentFlyTemplate(), bg), 5)
	enemies.AddEnemy(visibleRows+2, 4, SerpentFlyTemplate(), defaultMovement(SerpentFlyTemplate(), bg), 5)
	enemies.AddEnemy(visibleRows+4, 0, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)

	return bg, enemies
}

func Level3() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 19, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(visibleRows-2, 1, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(visibleRows-1, 1, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(visibleRows-2, 0, SerpentFlyTemplate(), defaultMovement(SerpentFlyTemplate(), bg), 10)
	enemies.AddEnemy(visibleRows+2, 3, SerpentFlyTemplate(), defaultMovement(SerpentFlyTemplate(), bg), 5)
	enemies.AddEnemy(visibleRows+4, 0, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)

	enemies.AddEnemy(6, 4, MedusaTemplate(), defaultMovement(MedusaTemplate(), bg), 20)
	enemies.AddEnemy(7, 4, MedusaTemplate(), defaultMovement(MedusaTemplate(), bg), 20)
	enemies.AddEnemy(8, 4, MedusaTemplate(), defaultMovement(MedusaTemplate(), bg), 20)

	return bg, enemies
}

func Level4() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 6, 18, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(3, 0, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(3, 1, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(3, 2, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(4, 0, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(4, 1, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(4, 2, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(5, 0, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(5, 1, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(5, 2, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(6, 1, MedusaTemplate(), defaultMovement(MedusaTemplate(), bg), 20)

	enemies.AddEnemy(8, 2, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(8, 3, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(8, 4, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(9, 2, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(9, 3, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(9, 4, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(10, 2, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(10, 3, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(10, 4, SlimeTemplate(), defaultMovement(SlimeTemplate(), bg), 2)
	enemies.AddEnemy(11, 3, MedusaTemplate(), defaultMovement(MedusaTemplate(), bg), 20)

	enemies.AddEnemy(13, 1, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)
	enemies.AddEnemy(13, 2, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)
	enemies.AddEnemy(13, 3, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)
	enemies.AddEnemy(14, 1, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)
	enemies.AddEnemy(14, 2, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)
	enemies.AddEnemy(14, 3, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)
	enemies.AddEnemy(15, 1, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)
	enemies.AddEnemy(15, 2, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)
	enemies.AddEnemy(15, 3, LizardFolkTemplate(), defaultMovement(LizardFolkTemplate(), bg), 10)
	enemies.AddEnemy(16, 2, MedusaTemplate(), defaultMovement(MedusaTemplate(), bg), 20)

	return bg, enemies
}

func Level5() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 6, 9, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)


	enemies.AddEnemy(visibleRows, 2, BeholderTemplate(), defaultMovement(BeholderTemplate(), bg), 10)
	enemies.AddEnemy(visibleRows+1, 1, BeholderTemplate(), defaultMovement(BeholderTemplate(), bg), 100)
	enemies.AddEnemy(visibleRows+1, 3, BeholderTemplate(), defaultMovement(BeholderTemplate(), bg), 100)



	return bg, enemies
}
