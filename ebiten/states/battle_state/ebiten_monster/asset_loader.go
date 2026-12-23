package ebiten_monster

import (
	"canon-tower-defense/ebiten/assets"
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
	case data.BeholderMonster:
		return BeholderImages()
	case data.LizardFolk:
		return LizardFolkImages()
	case data.PurpleWormName:
		return PurpleWorm()
	case data.Dragon:
		return Dragon()
	case data.SerpentFly:
		return SerpentFlyImages()
	case data.Medusa:
		return MedusaImages()
	case data.Slime:
		return SlimeImages()
	case data.Djinn:
		return DjinnImages()
	case data.DeathKnight:
		return DeathKnightImages()
	case data.FrostGiant:
		return FrostGiantImages()
	case data.OwlBear:
		return OwlBearImages()
	case data.Oni:
		return OniImages()
	case data.Samurai:
		return SamuraiImages()
	case data.Tengu:
		return TenguImages()
	case data.SlimeBoss:
		return SlimeImages()
	case data.AncientDragon:
		return AncientDragonImages()
	default:
		panic(fmt.Sprintf("No images for monster: %s", name))
	}
}

func BeholderImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.Beholder),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.BeholderHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.BeholderDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.BeholderAttack),
			128, 128,
		),
	}
}

func LizardFolkImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.LizardFolk),
			48, 72,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.LizardFolkHit),
			48, 72,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.LizardFolkDie),
			48, 72,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.LizardFolkAttack),
			144, 168,
		),
	}
}

func MedusaImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.Medusa),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.MedusaHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.MedusaDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.MedusaAttack),
			128, 128,
		),
	}
}

func SerpentFlyImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SerpentFly),
			32, 32,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SerpentFlyHit),
			32, 32,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SerpentFlyDie),
			32, 32,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SerpentFlyAttack),
			96, 96,
		),
	}
}

func SlimeImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.Slime),
			32, 32,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SlimeHit),
			32, 32,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SlimeDie),
			32, 32,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SlimeAttack),
			96, 96,
		),
	}
}

func PurpleWorm() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.PurpleWorm),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.PurpleWormHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.PurpleWormDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.PurpleWormAttack),
			128, 128,
		),
	}
}

func Dragon() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.Dragon),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DragonHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DragonDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DragonAttack),
			224, 224,
		),
	}
}

func DjinnImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.Djinn),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DjinnHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DjinnDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DjinnAttack),
			128, 64,
		),
	}
}

func AncientDragonImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.AncientDragon),
			96, 96,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.AncientDragonHit),
			96, 96,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.AncientDragonDie),
			96, 96,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.AncientDragonAttack),
			288, 288,
		),
	}
}

func DeathKnightImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DeathKnight),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DeathKnightHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DeathKnightDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.DeathKnightAttack),
			128, 128,
		),
	}
}

func FrostGiantImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.FrostGiant),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.FrostGiantHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.FrostGiantDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.FrostGiantAttack),
			128, 128,
		),
	}
}

func OniImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.Oni),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.OniHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.OniDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.OniAttack),
			64, 64,
		),
	}
}

func OwlBearImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.Owlbear),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.OwlbearHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.OwlbearDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.OwlbearAttack),
			128, 128,
		),
	}
}

func SamuraiImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.Samurai),
			32, 48,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SamuraiHit),
			32, 48,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SamuraiDie),
			32, 48,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.SamuraiAttack),
			96, 112,
		),
	}
}

func TenguImages() EbitenMonsterAnimationsSprites {
	return EbitenMonsterAnimationsSprites{
		Idle: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.Tengu),
			64, 64,
		),
		Hit: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.TenguHit),
			64, 64,
		),
		Dead: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.TenguDie),
			64, 64,
		),
		Attack: ebiten_sprite.NewAnimatedSprite(
			assets.DecodeImage(assets.TenguAttack),
			128, 128,
		),
	}
}
