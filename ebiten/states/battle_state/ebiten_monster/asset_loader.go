package ebiten_monster

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/assets/monster_assets"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/data"
	"fmt"
)

func LoadMonsterSounds(m *battle.Monster) EbitenMonsterSoundEffects {
	switch m.Name {
	case data.AncientDragon:
		return EbitenMonsterSoundEffects{Hit: ebiten_sound.MonsterHit, Dead: ebiten_sound.BossDie}
	case data.FrostGiant:
		return EbitenMonsterSoundEffects{Hit: ebiten_sound.MonsterHit, Dead: ebiten_sound.IceMonsterDie}
	default:
		return EbitenMonsterSoundEffects{Hit: ebiten_sound.MonsterHit, Dead: ebiten_sound.MonsterDie}
	}
}

func LoadMonsterImages(m *battle.Monster) EbitenMonsterAnimationsSprites {
	return LoadMonsterImagesByName(m.Name)
}

// LoadMonsterImagesByName is used where there's only a template (e.g. the player pool).
func LoadMonsterImagesByName(name string) EbitenMonsterAnimationsSprites {
	switch name {
	case data.Slime:
		return SlimeImages()
	case data.LizardFolk:
		return LizardFolkImages()
	case data.Medusa:
		return MedusaImages()
	case data.SerpentFly:
		return SerpentFlyImages()
	case data.BeholderMonster:
		return BeholderImages()
	default:
		panic(fmt.Sprintf("No images for monster: %s", name))
	}
}

func SlimeImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle:   slimeSheet(monster_assets.Slime),
		Move:   slimeSheet(monster_assets.SlimeMove),
		Hit:    slimeSheet(monster_assets.SlimeHit),
		Dead:   slimeSheet(monster_assets.SlimeDie),
		Attack: slimeSheet(monster_assets.SlimeAttack),
	}
}

func slimeSheet(file []byte) ebiten_sprite.AnimatedSpriteSheet {
	return ebiten_sprite.NewAnimatedSpriteSheet(
		assets.DecodeImage(file), 96, 96).
		WithBody(32, 32, 64)
}

func SerpentFlyImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle:   serpentFlySheets(monster_assets.SerpentFly),
		Move:   serpentFlySheets(monster_assets.SerpentFlyMove),
		Hit:    serpentFlySheets(monster_assets.SerpentFlyHit),
		Dead:   serpentFlySheets(monster_assets.SerpentFlyDie),
		Attack: serpentFlySheets(monster_assets.SerpentFlyAttack),
	}
}

func serpentFlySheets(file []byte) ebiten_sprite.AnimatedSpriteSheet {
	return ebiten_sprite.NewAnimatedSpriteSheet(
		assets.DecodeImage(file), 96, 96).
		WithBody(32, 48, 64)
}

func LizardFolkImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle:   lizardFolkSheets(monster_assets.LizardFolk),
		Move:   lizardFolkSheets(monster_assets.LizardFolkMove),
		Hit:    lizardFolkSheets(monster_assets.LizardFolkHit),
		Dead:   lizardFolkSheets(monster_assets.LizardFolkDie),
		Attack: lizardFolkSheets(monster_assets.LizardFolkAttack),
	}
}

func lizardFolkSheets(file []byte) ebiten_sprite.AnimatedSpriteSheet {
	return ebiten_sprite.NewAnimatedSpriteSheet(
		assets.DecodeImage(file), 96, 112).
		WithBody(32, 48, 64)

}

func MedusaImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle:   medusaSheets(monster_assets.Medusa),
		Move:   medusaSheets(monster_assets.MedusaMove),
		Hit:    medusaSheets(monster_assets.MedusaHit),
		Dead:   medusaSheets(monster_assets.MedusaDie),
		Attack: medusaSheets(monster_assets.MedusaAttack),
	}
}

func medusaSheets(file []byte) ebiten_sprite.AnimatedSpriteSheet {
	return ebiten_sprite.NewAnimatedSpriteSheet(
		assets.DecodeImage(file), 128, 128).
		WithBody(40, 48, 96)
}

func BeholderImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle:   beholderSheets(monster_assets.Beholder),
		Move:   beholderSheets(monster_assets.BeholderMove),
		Hit:    beholderSheets(monster_assets.BeholderHit),
		Dead:   beholderSheets(monster_assets.BeholderDie),
		Attack: beholderSheets(monster_assets.BeholderAttack),
	}
}

func beholderSheets(file []byte) ebiten_sprite.AnimatedSpriteSheet {
	return ebiten_sprite.NewAnimatedSpriteSheet(
		assets.DecodeImage(file), 128, 128).
		WithBody(48, 48, 96)
}
