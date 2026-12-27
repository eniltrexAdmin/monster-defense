package data

import "canon-tower-defense/game/monster"

const PurpleWormName string = "worm"
const Dragon string = "dragon"
const Djinn string = "djinn"
const DeathKnight string = "death_knight"
const FrostGiant string = "frost_giant"
const Oni string = "oni"
const OwlBear string = "owl_bear"
const Samurai string = "samurai"
const Tengu string = "tengu"
const SlimeBoss string = "slimeBoss"
const AncientDragon string = "ancientDragon"

func PurpleWormTemplate() monster.Template {
	return monster.Template{
		Name:         PurpleWormName,
		HealthPoints: monster.HP(15),
		Attack:       monster.Attack(4),
	}
}

func DragonTemplate() monster.Template {
	return monster.Template{
		Name:         Dragon,
		HealthPoints: monster.HP(150),
		Attack:       monster.Attack(30),
	}
}

func DjinnTemplate() monster.Template {
	return monster.Template{
		Name:         Djinn,
		HealthPoints: monster.HP(20),
		Attack:       monster.Attack(8),
	}
}

func DeathKnightTemplate() monster.Template {
	return monster.Template{
		Name:         DeathKnight,
		HealthPoints: monster.HP(20),
		Attack:       monster.Attack(10),
	}
}

func FrostGianTemplate() monster.Template {
	return monster.Template{
		Name:         FrostGiant,
		HealthPoints: monster.HP(50),
		Attack:       monster.Attack(7),
	}
}

func OniTemplate() monster.Template {
	return monster.Template{
		Name:         Oni,
		HealthPoints: monster.HP(35),
		Attack:       monster.Attack(4),
	}
}

func OwlBearTemplate() monster.Template {
	return monster.Template{
		Name:         OwlBear,
		HealthPoints: monster.HP(15),
		Attack:       monster.Attack(3),
	}
}

func SamuraiTemplate() monster.Template {
	return monster.Template{
		Name:         Samurai,
		HealthPoints: monster.HP(70),
		Attack:       monster.Attack(3),
	}
}

func TenguTemplate() monster.Template {
	return monster.Template{
		Name:         Tengu,
		HealthPoints: monster.HP(5),
		Attack:       monster.Attack(2),
	}
}

func FastSlime() monster.Template {
	return monster.Template{
		Name:         SlimeBoss,
		HealthPoints: monster.HP(1),
		Attack:       monster.Attack(1),
	}
}

func AncientDragonTemplate() monster.Template {
	return monster.Template{
		Name:         AncientDragon,
		HealthPoints: monster.HP(300),
		Attack:       monster.Attack(20),
	}
}
