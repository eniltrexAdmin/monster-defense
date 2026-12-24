package state_factory

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state"
	"canon-tower-defense/ebiten/states/confirm_state"
	"canon-tower-defense/ebiten/states/level_selection"
	"canon-tower-defense/ebiten/states/shop"
	"canon-tower-defense/game/campaign"
	"canon-tower-defense/game/data"
	"fmt"
)

type CanonTowerDefenseStaticStateFactory struct {
	sessPointer   *campaign.Session
	images        assets.Images
	boxFactory    *gui_helpers.BoxFactory
	buttonFactory *gui_helpers.ButtonFactory
}

func NewCanonTowerDefenseStaticStateFactory(sesPointer *campaign.Session, images assets.Images) CanonTowerDefenseStaticStateFactory {
	return CanonTowerDefenseStaticStateFactory{
		sessPointer:   sesPointer,
		images:        images,
		boxFactory:    gui_helpers.NewBoxFactory(images.Box),
		buttonFactory: gui_helpers.NewButtonFactory(images.Button),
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
	case states.ConfirmStateName:
		return sgs.confirm(params...)
	default:
		panic(fmt.Sprintf("Unknown state name: %s", stateName))
	}
}

func getLevel(params ...any) int {
	if len(params) < 1 {
		panic(fmt.Errorf("missing parameter: level"))
	}
	level, ok := params[0].(int)
	if !ok {
		panic(fmt.Errorf("invalid parameter type: level"))
	}
	return level
}

func (sgs CanonTowerDefenseStaticStateFactory) battleState(level int) states.State {
	return battle_state.NewBattleState(sgs.sessPointer, level, sgs.images.Money, sgs.images.Buildings, sgs.buttonFactory)
}

func (sgs CanonTowerDefenseStaticStateFactory) levelSelection() states.State {
	return level_selection.NewLevelSelection(sgs.sessPointer, sgs.images.Buildings, sgs.images.Money, sgs.buttonFactory)
}

func (sgs CanonTowerDefenseStaticStateFactory) shop() states.State {
	return shop.NewShop(sgs.sessPointer, data.HardcodedShopCatalog{}, sgs.images.Money, sgs.boxFactory, sgs.buttonFactory)
}

func (sgs CanonTowerDefenseStaticStateFactory) confirm(params ...any) states.State {
	if len(params) < 2 {
		panic(fmt.Errorf("missing parameters: question, onConfirm"))
	}
	question, ok := params[0].(string)
	if !ok {
		panic(fmt.Errorf("invalid parameter type: question"))
	}
	onConfirm, ok := params[1].(func() error)
	if !ok {
		panic(fmt.Errorf("invalid parameter type: onConfirm"))
	}
	return confirm_state.NewConfirmState(sgs.boxFactory, sgs.buttonFactory, question, onConfirm)
}
