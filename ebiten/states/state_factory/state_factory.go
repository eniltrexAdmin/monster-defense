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
	"fmt"
)

type CanonTowerDefenseStaticStateFactory struct {
	sessPointer           *campaign.Session
	images                assets.Images
	boxFactory            *gui_helpers.BoxFactory
	buttonFactory         *gui_helpers.ButtonFactory
	quantityButtonFactory *gui_helpers.ButtonFactory
}

func NewCanonTowerDefenseStaticStateFactory(sesPointer *campaign.Session, images assets.Images) CanonTowerDefenseStaticStateFactory {
	return CanonTowerDefenseStaticStateFactory{
		sessPointer:           sesPointer,
		images:                images,
		boxFactory:            gui_helpers.NewBoxFactory(images.Box),
		buttonFactory:         gui_helpers.NewButtonFactory(images.Button),
		quantityButtonFactory: gui_helpers.NewQuantityButtonFactory(images.QuantityButton),
	}
}

func (sgs CanonTowerDefenseStaticStateFactory) Create(stateName string, params ...any) states.State {
	switch stateName {
	case states.BattleStateName:
		return sgs.battleState(getLevel(params...))
	case states.LevelSelectionStateName:
		return sgs.levelSelection()
	case states.ShopStateName:
		return sgs.shop()
	default:
		panic(fmt.Sprintf("Unknown state name: %s", stateName))
	}
}

func getLevel(params ...any) campaign.Level {
	if len(params) < 1 {
		panic(fmt.Errorf("missing parameter: level"))
	}
	level, ok := params[0].(campaign.Level)
	if !ok {
		panic(fmt.Errorf("invalid parameter type: level"))
	}
	return level
}

func (sgs CanonTowerDefenseStaticStateFactory) battleState(level campaign.Level) states.State {
	return battle_state.NewBattleState(
		sgs.sessPointer,
		level,
		sgs.images.ShopIcons.Money,
		sgs.images.Buildings,
		sgs.buttonFactory,
		sgs.boxFactory)
}

func (sgs CanonTowerDefenseStaticStateFactory) levelSelection() states.State {
	return level_selection.NewLevelSelection(sgs.sessPointer, sgs.images.Buildings, sgs.images.ShopIcons.Money, sgs.buttonFactory)
}

func (sgs CanonTowerDefenseStaticStateFactory) shop() states.State {
	return shop.NewShop(
		sgs.sessPointer,
		data.HardcodedShopCatalog{},
		sgs.boxFactory,
		sgs.buttonFactory,
		sgs.quantityButtonFactory,
		sgs.images.ShopIcons)
}
