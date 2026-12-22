package data

import "canon-tower-defense/game"

const BeholderMonster string = "beholder"
const LizardFolk string = "lizard"
const Medusa string = "medusa"
const Slime string = "slime"
const SerpentFly string = "serpent"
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

func SlimeTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         Slime,
		HealthPoints: game.HP(1),
		Attack:       game.Attack(1),
		CostMoney:    1,
		RewardMoney:  1,
		Movement:     game.NewStraightMovement(1),
	}
}

func SerpentFlyTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         SerpentFly,
		HealthPoints: game.HP(2),
		Attack:       game.Attack(1),
		Movement:     game.NewStraightMovement(1),
	}
}

func BeholderTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         BeholderMonster,
		HealthPoints: game.HP(3),
		Attack:       game.Attack(1),
		Movement:     game.NewStraightMovement(1),
	}
}

func LizardFolkTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         LizardFolk,
		HealthPoints: game.HP(5),
		Attack:       game.Attack(2),
		Movement:     game.NewStraightMovement(1),
	}
}

func MedusaTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         Medusa,
		HealthPoints: game.HP(6),
		Attack:       game.Attack(3),
		CostMoney:    6,
		RewardMoney:  3,
		Movement:     game.NewStraightMovement(1),
	}
}

func PurpleWormTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         PurpleWormName,
		HealthPoints: game.HP(15),
		Attack:       game.Attack(4),
		Movement:     game.NewStraightMovement(1),
	}
}

func DragonTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         Dragon,
		HealthPoints: game.HP(150),
		Attack:       game.Attack(30),
		Movement:     game.NewStraightMovement(1),
	}
}

func DjinnTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         Djinn,
		HealthPoints: game.HP(20),
		Attack:       game.Attack(8),
		CostMoney:    20,
		RewardMoney:  8,
		Movement:     game.NewStraightMovement(1),
	}
}

func DeathKnightTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         DeathKnight,
		HealthPoints: game.HP(20),
		Attack:       game.Attack(10),
		Movement:     game.NewStraightMovement(1),
	}
}

func FrostGianTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         FrostGiant,
		HealthPoints: game.HP(50),
		Attack:       game.Attack(7),
		Movement:     game.NewStraightMovement(1),
	}
}

func OniTemplate(m *game.ZigZagMovement) game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         Oni,
		HealthPoints: game.HP(35),
		Attack:       game.Attack(4),
		Movement:     m,
	}
}

func OwlBearTemplate(m *game.ZigZagMovement) game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         OwlBear,
		HealthPoints: game.HP(15),
		Attack:       game.Attack(3),
		Movement:     m,
	}
}

func SamuraiTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         Samurai,
		HealthPoints: game.HP(70),
		Attack:       game.Attack(3),
		Movement:     game.NewStraightMovement(1),
	}
}

func TenguTemplate(m *game.ZigZagMovement) game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         Tengu,
		HealthPoints: game.HP(5),
		Attack:       game.Attack(2),
		Movement:     m,
	}
}

func FastSlime() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         SlimeBoss,
		HealthPoints: game.HP(1),
		Attack:       game.Attack(1),
		Movement:     game.NewStraightMovement(2),
	}
}

func AncientDragonTemplate() game.MonsterTemplate {
	return game.MonsterTemplate{
		Name:         AncientDragon,
		HealthPoints: game.HP(300),
		Attack:       game.Attack(20),
		Movement:     game.NewStraightMovement(1),
	}
}
