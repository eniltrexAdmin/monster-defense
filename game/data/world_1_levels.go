package data

import (
	"canon-tower-defense/game/battle"
)

//┌───────┬───────────────────────────┬───────────────┐
//│ Level │                           │ Cheapest army │
//├───────┼───────────────────────────┼───────────────┤
//│ 1     │ same                      │ 7             │
//├───────┼───────────────────────────┼───────────────┤
//│ 2     │ same                      │ 12            │
//├───────┼───────────────────────────┼───────────────┤
//│ 3     │ new: lizards              │ 22            │
//├───────┼───────────────────────────┼───────────────┤
//│ 4     │ your old 3: medusas       │ 43            │
//├───────┼───────────────────────────┼───────────────┤
//│ 5     │ new: a mix                │ 67            │
//├───────┼───────────────────────────┼───────────────┤
//│ 6     │ your old 4: the horde     │ 102           │
//├───────┼───────────────────────────┼───────────────┤
//│ 7     │ new: one beholder         │ 100           │
//├───────┼───────────────────────────┼───────────────┤
//│ 8     │ your old 5, plus 4 guards │ 123           │
//└───────┴───────────────────────────┴───────────────┘

var world1Levels = []levelBuilder{Level1, Level2, Level3, Level4, Level5, Level6, Level7, Level8}

func Level1() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 9, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(visibleRows-3, 2, SlimeEnemy())
	enemies.AddEnemy(visibleRows-2, 1, SlimeEnemy())
	enemies.AddEnemy(visibleRows-2, 3, SlimeEnemy())
	enemies.AddEnemy(visibleRows-1, 2, SlimeEnemy())
	enemies.AddEnemy(visibleRows, 2, SerpentFlyEnemy())

	return bg, enemies
}

func Level2() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 15, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(visibleRows-2, 1, SlimeEnemy())
	enemies.AddEnemy(visibleRows-1, 1, SlimeEnemy())
	enemies.AddEnemy(visibleRows, 1, SlimeEnemy())
	enemies.AddEnemy(visibleRows, 2, SerpentFlyEnemy())
	enemies.AddEnemy(visibleRows+1, 3, SerpentFlyEnemy())
	enemies.AddEnemy(visibleRows+2, 4, SerpentFlyEnemy())
	enemies.AddEnemy(visibleRows+4, 0, LizardFolkEnemy())

	return bg, enemies
}

// Level3 introduces the lizards as the main enemy.
func Level3() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 10, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(3, 0, SerpentFlyEnemy())
	enemies.AddEnemy(3, 4, SerpentFlyEnemy())
	enemies.AddEnemy(5, 1, SlimeEnemy())
	enemies.AddEnemy(5, 3, SlimeEnemy())
	enemies.AddEnemy(6, 2, LizardFolkEnemy())
	enemies.AddEnemy(8, 0, SerpentFlyEnemy())
	enemies.AddEnemy(8, 4, SerpentFlyEnemy())
	enemies.AddEnemy(9, 1, LizardFolkEnemy())
	enemies.AddEnemy(9, 3, LizardFolkEnemy())

	return bg, enemies
}

func Level4() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 19, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(visibleRows-2, 1, SlimeEnemy())
	enemies.AddEnemy(visibleRows-1, 1, SlimeEnemy())
	enemies.AddEnemy(visibleRows-2, 0, SerpentFlyEnemy())
	enemies.AddEnemy(visibleRows+2, 3, SerpentFlyEnemy())
	enemies.AddEnemy(visibleRows+4, 0, LizardFolkEnemy())

	enemies.AddEnemy(7, 4, MedusaEnemy())
	enemies.AddEnemy(8, 4, MedusaEnemy())
	enemies.AddEnemy(9, 4, MedusaEnemy())

	return bg, enemies
}

// Level5 mixes lizards and medusas in every column.
func Level5() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 12, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(3, 0, LizardFolkEnemy())
	enemies.AddEnemy(3, 4, LizardFolkEnemy())
	enemies.AddEnemy(4, 2, SerpentFlyEnemy())
	enemies.AddEnemy(5, 1, SerpentFlyEnemy())
	enemies.AddEnemy(5, 3, SerpentFlyEnemy())
	enemies.AddEnemy(6, 2, MedusaEnemy())
	enemies.AddEnemy(8, 0, LizardFolkEnemy())
	enemies.AddEnemy(8, 4, LizardFolkEnemy())
	enemies.AddEnemy(9, 1, MedusaEnemy())
	enemies.AddEnemy(9, 3, MedusaEnemy())
	enemies.AddEnemy(11, 2, LizardFolkEnemy())

	return bg, enemies
}

func Level6() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 6, 18, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(3, 0, SlimeEnemy())
	enemies.AddEnemy(3, 1, SlimeEnemy())
	enemies.AddEnemy(3, 2, SlimeEnemy())
	enemies.AddEnemy(4, 0, SlimeEnemy())
	enemies.AddEnemy(4, 1, SlimeEnemy())
	enemies.AddEnemy(4, 2, SlimeEnemy())
	enemies.AddEnemy(5, 0, SlimeEnemy())
	enemies.AddEnemy(5, 1, SlimeEnemy())
	enemies.AddEnemy(5, 2, SlimeEnemy())
	enemies.AddEnemy(6, 1, MedusaEnemy())

	enemies.AddEnemy(8, 3, SlimeEnemy())
	enemies.AddEnemy(8, 4, SlimeEnemy())
	enemies.AddEnemy(8, 5, SlimeEnemy())
	enemies.AddEnemy(9, 3, SlimeEnemy())
	enemies.AddEnemy(9, 4, SlimeEnemy())
	enemies.AddEnemy(9, 5, SlimeEnemy())
	enemies.AddEnemy(10, 3, SlimeEnemy())
	enemies.AddEnemy(10, 4, SlimeEnemy())
	enemies.AddEnemy(10, 5, SlimeEnemy())
	enemies.AddEnemy(11, 4, MedusaEnemy())

	enemies.AddEnemy(13, 1, LizardFolkEnemy())
	enemies.AddEnemy(13, 2, LizardFolkEnemy())
	enemies.AddEnemy(13, 3, LizardFolkEnemy())
	enemies.AddEnemy(14, 1, LizardFolkEnemy())
	enemies.AddEnemy(14, 2, LizardFolkEnemy())
	enemies.AddEnemy(14, 3, LizardFolkEnemy())
	enemies.AddEnemy(15, 1, LizardFolkEnemy())
	enemies.AddEnemy(15, 2, LizardFolkEnemy())
	enemies.AddEnemy(15, 3, LizardFolkEnemy())
	enemies.AddEnemy(16, 2, MedusaEnemy())

	return bg, enemies
}

// Level7 is the first beholder, alone but well guarded.
func Level7() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 11, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(3, 1, LizardFolkEnemy())
	enemies.AddEnemy(3, 3, LizardFolkEnemy())
	enemies.AddEnemy(5, 0, MedusaEnemy())
	enemies.AddEnemy(5, 4, MedusaEnemy())
	enemies.AddEnemy(7, 2, BeholderEnemy())
	enemies.AddEnemy(8, 1, LizardFolkEnemy())
	enemies.AddEnemy(8, 3, LizardFolkEnemy())
	enemies.AddEnemy(10, 0, MedusaEnemy())
	enemies.AddEnemy(10, 4, MedusaEnemy())

	return bg, enemies
}

func Level8() (*battle.Battleground, battle.MonsterTeam) {
	const columns, rows, visibleRows = 5, 9, 5
	bg := battle.NewBattleGround(columns, rows, visibleRows)
	enemies := battle.NewEnemyTeam(bg)

	enemies.AddEnemy(3, 1, LizardFolkEnemy())
	enemies.AddEnemy(3, 3, LizardFolkEnemy())
	enemies.AddEnemy(7, 0, MedusaEnemy())
	enemies.AddEnemy(7, 4, MedusaEnemy())

	enemies.AddEnemy(visibleRows, 2, BeholderEnemy())
	enemies.AddEnemy(visibleRows+1, 1, BeholderEnemy())
	enemies.AddEnemy(visibleRows+1, 3, BeholderEnemy())

	return bg, enemies
}
