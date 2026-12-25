package assets

import (
	_ "embed"
)

// Level selection

//go:embed logo.png
var LogoPng []byte

//go:embed money.png
var money []byte

//go:embed "ui/button_normal.png"
var buttonNormal []byte

//go:embed "ui/button_pressed.png"
var buttonPressed []byte

//go:embed "ui/button_selected.png"
var buttonSelected []byte

//go:embed "ui/background_box.png"
var backgroundBox []byte

// Shop

//go:embed "shop/shop_title.png"
var ShopTitle []byte

//go:embed "shop/price_banner.png"
var PriceBanner []byte

//go:embed "shop/offer_bg.png"
var OfferBackground []byte

// Battle State

//go:embed buildings.png
var Buildings []byte

//go:embed battle_state/attack_button_normal.png
var AttackButton []byte

//go:embed battle_state/attack_button_pressed.png
var AttackPressed []byte

// Monsters:

//go:embed "monsters/Beholder_idle.png"
var Beholder []byte

//go:embed "monsters/Beholder_hit.png"
var BeholderHit []byte

//go:embed "monsters/Beholder_die.png"
var BeholderDie []byte

//go:embed "monsters/Beholder_attack_green.png"
var BeholderAttack []byte

//go:embed "monsters/Lizardfolk_idle.png"
var LizardFolk []byte

//go:embed "monsters/Lizardfolk_hit.png"
var LizardFolkHit []byte

//go:embed "monsters/Lizardfolk_die.png"
var LizardFolkDie []byte

//go:embed "monsters/Lizardfolk_attack.png"
var LizardFolkAttack []byte

//go:embed "monsters/PurpleWorm_idle.png"
var PurpleWorm []byte

//go:embed "monsters/PurpleWorm_hit.png"
var PurpleWormHit []byte

//go:embed "monsters/PurpleWorm_die.png"
var PurpleWormDie []byte

//go:embed "monsters/PurpleWorm_attack.png"
var PurpleWormAttack []byte

//go:embed "monsters/AdultRedDragon_idle.png"
var Dragon []byte

//go:embed "monsters/AdultRedDragon_hit.png"
var DragonHit []byte

//go:embed "monsters/AdultRedDragon_die.png"
var DragonDie []byte

//go:embed "monsters/AdultRedDragon_attack.png"
var DragonAttack []byte

//go:embed "monsters/Medusa_idle.png"
var Medusa []byte

//go:embed "monsters/Medusa_hit.png"
var MedusaHit []byte

//go:embed "monsters/Medusa_die.png"
var MedusaDie []byte

//go:embed "monsters/Medusa_attack.png"
var MedusaAttack []byte

//go:embed "monsters/SerpentFly_idle.png"
var SerpentFly []byte

//go:embed "monsters/SerpentFly_hit.png"
var SerpentFlyHit []byte

//go:embed "monsters/SerpentFly_die.png"
var SerpentFlyDie []byte

//go:embed "monsters/SerpentFly_attack.png"
var SerpentFlyAttack []byte

//go:embed "monsters/Slime_idle.png"
var Slime []byte

//go:embed "monsters/Slime_hit.png"
var SlimeHit []byte

//go:embed "monsters/Slime_die.png"
var SlimeDie []byte

//go:embed "monsters/Slime_attack.png"
var SlimeAttack []byte

//go:embed "monsters/Djinn_idle.png"
var Djinn []byte

//go:embed "monsters/Djinn_hit.png"
var DjinnHit []byte

//go:embed "monsters/Djinn_die.png"
var DjinnDie []byte

//go:embed "monsters/Djinn_attack.png"
var DjinnAttack []byte

//go:embed "monsters/AncientBlackDragon_idle.png"
var AncientDragon []byte

//go:embed "monsters/AncientBlackDragon_hit.png"
var AncientDragonHit []byte

//go:embed "monsters/AncientBlackDragon_die.png"
var AncientDragonDie []byte

//go:embed "monsters/AncientBlackDragon_attack.png"
var AncientDragonAttack []byte

//go:embed "monsters/DeathKnight_idle.png"
var DeathKnight []byte

//go:embed "monsters/DeathKnight_hit.png"
var DeathKnightHit []byte

//go:embed "monsters/DeathKnight_die.png"
var DeathKnightDie []byte

//go:embed "monsters/DeathKnight_attack.png"
var DeathKnightAttack []byte

//go:embed "monsters/FrostGiant_idle.png"
var FrostGiant []byte

//go:embed "monsters/FrostGiant_hit.png"
var FrostGiantHit []byte

//go:embed "monsters/FrostGiant_die.png"
var FrostGiantDie []byte

//go:embed "monsters/FrostGiant_attack.png"
var FrostGiantAttack []byte

//go:embed "monsters/Oni_idle.png"
var Oni []byte

//go:embed "monsters/Oni_hit.png"
var OniHit []byte

//go:embed "monsters/Oni_die.png"
var OniDie []byte

//go:embed "monsters/Oni_attack.png"
var OniAttack []byte

//go:embed "monsters/Owlbear_idle.png"
var Owlbear []byte

//go:embed "monsters/Owlbear_hit.png"
var OwlbearHit []byte

//go:embed "monsters/Owlbear_die.png"
var OwlbearDie []byte

//go:embed "monsters/Owlbear_attack.png"
var OwlbearAttack []byte

//go:embed "monsters/Samurai_idle.png"
var Samurai []byte

//go:embed "monsters/Samurai_hit.png"
var SamuraiHit []byte

//go:embed "monsters/Samurai_die.png"
var SamuraiDie []byte

//go:embed "monsters/Samurai_attack.png"
var SamuraiAttack []byte

//go:embed "monsters/Tengu_idle.png"
var Tengu []byte

//go:embed "monsters/Tengu_hit.png"
var TenguHit []byte

//go:embed "monsters/Tengu_die.png"
var TenguDie []byte

//go:embed "monsters/Tengu_attack.png"
var TenguAttack []byte

//go:embed "game_over.wav"
var GameOverSound []byte

//go:embed "victory.wav"
var VictorySound []byte

//go:embed "ui/select_level.wav"
var SelectSound []byte

//go:embed "ui/hover_level.wav"
var LevelHoverSound []byte

//go:embed "monsters/sounds/monster_hit.wav"
var MonsterHitSound []byte

//go:embed "monsters/sounds/monster_die.wav"
var MonsterDieSound []byte

//go:embed "monsters/sounds/boss_death.wav"
var BossDieSound []byte

//go:embed "monsters/sounds/ice_monster_death.wav"
var IceMonsterDeath []byte
