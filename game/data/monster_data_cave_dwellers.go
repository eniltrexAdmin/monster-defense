package data

import "canon-tower-defense/game/monster"

const BeholderMonster string = "beholder"
const LizardFolk string = "lizard"
const Medusa string = "medusa"
const Slime string = "slime"
const SerpentFly string = "serpent"

func SlimeTemplate() monster.Template {
	return monster.Template{
		Name:         Slime,
		HealthPoints: monster.HP(1),
		Attack:       monster.Attack(1),
	}
}

func SerpentFlyTemplate() monster.Template {
	return monster.Template{
		Name:         SerpentFly,
		HealthPoints: monster.HP(3),
		Attack:       monster.Attack(1),
	}
}

func LizardFolkTemplate() monster.Template {
	return monster.Template{
		Name:         LizardFolk,
		HealthPoints: monster.HP(5),
		Attack:       monster.Attack(2),
	}
}

func MedusaTemplate() monster.Template {
	return monster.Template{
		Name:         Medusa,
		HealthPoints: monster.HP(20),
		Attack:       monster.Attack(5),
	}
}

func BeholderTemplate() monster.Template {
	return monster.Template{
		Name:         BeholderMonster,
		HealthPoints: monster.HP(50),
		Attack:       monster.Attack(4),
	}
}
