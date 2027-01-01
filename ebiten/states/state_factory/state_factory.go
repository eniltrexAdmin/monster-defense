package state_factory

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state"
	"canon-tower-defense/ebiten/states/level_selection"
	"canon-tower-defense/ebiten/states/shop"
	"canon-tower-defense/game/campaign"
	"canon-tower-defense/game/data"
)

type MonsterDefenseStaticStateFactory struct {
	sessPointer           *campaign.Session
	images                assets.Images
	boxFactory            *gui_helpers.BoxFactory
	buttonFactory         *gui_helpers.ButtonFactory
	quantityButtonFactory *gui_helpers.ButtonFactory
}

func NewCanonTowerDefenseStaticStateFactory(sesPointer *campaign.Session, images assets.Images) MonsterDefenseStaticStateFactory {
	return MonsterDefenseStaticStateFactory{
		sessPointer:           sesPointer,
		images:                images,
		boxFactory:            gui_helpers.NewBoxFactory(images.Box),
		buttonFactory:         gui_helpers.NewButtonFactory(images.Button),
		quantityButtonFactory: gui_helpers.NewQuantityButtonFactory(images.QuantityButton),
	}
}

func (sgs MonsterDefenseStaticStateFactory) BattleState(level campaign.Level) states.State {
	return battle_state.NewBattleState(
		sgs.sessPointer,
		level,
		sgs.images.ShopIcons.Money,
		sgs.images.Buildings,
		sgs.buttonFactory,
		sgs.boxFactory)
}

func (sgs MonsterDefenseStaticStateFactory) LevelSelectionState(world campaign.World) states.State {
	return level_selection.NewLevelSelection(sgs.sessPointer, world, sgs.images.Buildings, sgs.images.ShopIcons.Money, sgs.buttonFactory)
}

func (sgs MonsterDefenseStaticStateFactory) ShopState() states.State {
	return shop.NewShop(
		sgs.sessPointer,
		data.HardcodedShopCatalog{},
		sgs.boxFactory,
		sgs.buttonFactory,
		sgs.quantityButtonFactory,
		sgs.images.ShopIcons)
}
