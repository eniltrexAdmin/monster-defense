package state_factory

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state"
	"canon-tower-defense/ebiten/states/level_selection"
	"canon-tower-defense/ebiten/states/shop"
	"canon-tower-defense/ebiten/states/world_selection"
	"canon-tower-defense/game/campaign"
	"canon-tower-defense/game/data"
)

type MonsterDefenseStaticStateFactory struct {
	sessPointer   *campaign.Session
	images        assets.Images
	boxFactory    *gui_helpers.BoxFactory
	buttonFactory *gui_helpers.ButtonFactory
}

func NewMonsterTowerDefenseStaticStateFactory(sesPointer *campaign.Session, images assets.Images) MonsterDefenseStaticStateFactory {
	return MonsterDefenseStaticStateFactory{
		sessPointer: sesPointer,
		images:      images,
		boxFactory:  gui_helpers.NewBoxFactory(images.Box),
		buttonFactory: gui_helpers.NewButtonFactory(
			images.Button, images.QuantityButton, images.BackButton, images.BackArrow),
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

func (sgs MonsterDefenseStaticStateFactory) WorldSelectionState() states.State {
	return world_selection.NewWorldSelection(sgs.sessPointer, sgs.images.World)
}

func (sgs MonsterDefenseStaticStateFactory) LevelSelectionState(world campaign.World) states.State {
	return level_selection.NewLevelSelection(
		sgs.sessPointer,
		world,
		sgs.images.World.Levels[world.Number()-1],
		sgs.images.Buildings,
		sgs.images.ShopIcons.Money,
		sgs.buttonFactory)
}

func (sgs MonsterDefenseStaticStateFactory) ShopState() states.State {
	return shop.NewShop(
		sgs.sessPointer,
		data.HardcodedShopCatalog{},
		sgs.boxFactory,
		sgs.buttonFactory,
		sgs.images.ShopIcons)
}
