package assets

import (
	_ "embed"
)

// World selection

//go:embed "world_selection/world_map.png"
var worldMap []byte

//go:embed "world_selection/world_fog.png"
var worldFog []byte

// Level selection

//go:embed "level_selection/world_1.png"
var world1Levels []byte

//go:embed "level_selection/world_2.png"
var world2Levels []byte

//go:embed "level_selection/world_3.png"
var world3Levels []byte

//go:embed "level_selection/world_4.png"
var world4Levels []byte

//go:embed "ui/back_arrow.png"
var backArrow []byte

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

//go:embed "ui/button_back_normal.png"
var buttonBackNormal []byte

//go:embed "ui/button_back_pressed.png"
var buttonBackPressed []byte

//go:embed "ui/button_back_selected.png"
var buttonBackSelected []byte

//go:embed "ui/background_box.png"
var backgroundBox []byte

// Shop

//go:embed "shop/shop_title.png"
var ShopTitle []byte

//go:embed "shop/price_banner.png"
var PriceBanner []byte

//go:embed "shop/offer_bg.png"
var OfferBackground []byte

//go:embed "shop/hp_icon.png"
var HpIcon []byte

//go:embed "ui/quantity_button.png"
var QuantityButton []byte

//go:embed "ui/quantity_button_pressed.png"
var QuantityButtonPressed []byte

//go:embed "ui/quantity_button_selected.png"
var QuantityButtonSelected []byte

// Battle State

//go:embed buildings.png
var Buildings []byte

//go:embed battle_state/attack_button_normal.png
var AttackButton []byte

//go:embed battle_state/attack_button_pressed.png
var AttackPressed []byte

//go:embed battle_state/sword_icon.png
var SwordIcon []byte

//go:embed battle_state/cancel_icon.png
var CancelIcon []byte

// TODO: Sounds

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
