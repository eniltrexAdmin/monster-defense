package data

import (
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/monster"
)

const BeholderMonster string = "beholder"
const LizardFolk string = "lizard"
const Medusa string = "medusa"
const Slime string = "slime"
const SerpentFly string = "serpent"

func SlimeTemplate() monster.Template {
	return monster.Template{
		Name:         Slime,
		HealthPoints: monster.HP(3),
		Attack:       monster.Attack(2),
	}
}

func SlimeEnemy() battle.Enemy {
	return battle.Enemy{
		Template: SlimeTemplate(),
		Movement: battle.NewStraightMovement(1),
		Reward:   2,
	}
}

func SerpentFlyTemplate() monster.Template {
	return monster.Template{
		Name:         SerpentFly,
		HealthPoints: monster.HP(6),
		Attack:       monster.Attack(3),
	}
}

func SerpentFlyEnemy() battle.Enemy {
	return battle.Enemy{
		Template: SerpentFlyTemplate(),
		Movement: battle.NewStraightMovement(2),
		Reward:   5,
	}
}

func LizardFolkTemplate() monster.Template {
	return monster.Template{
		Name:         LizardFolk,
		HealthPoints: monster.HP(12),
		Attack:       monster.Attack(5),
	}
}

func LizardFolkEnemy() battle.Enemy {
	return battle.Enemy{
		Template: LizardFolkTemplate(),
		Movement: battle.NewStraightMovement(1),
		Reward:   10,
	}
}

func MedusaTemplate() monster.Template {
	return monster.Template{
		Name:         Medusa,
		HealthPoints: monster.HP(22),
		Attack:       monster.Attack(8),
	}
}

func MedusaEnemy() battle.Enemy {
	return battle.Enemy{
		Template: MedusaTemplate(),
		Movement: battle.NewStraightMovement(1),
		Reward:   20,
	}
}

func BeholderTemplate() monster.Template {
	return monster.Template{
		Name:         BeholderMonster,
		HealthPoints: monster.HP(50),
		Attack:       monster.Attack(10),
	}
}

func BeholderEnemy() battle.Enemy {
	return battle.Enemy{
		Template: BeholderTemplate(),
		Movement: battle.NewStraightMovement(1),
		Reward:   100,
	}
}
