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

// The frame of background_box.png, in pixels: adjust it to the real image.
const boxBorder = 16
const boxScale = 1

type CanonTowerDefenseStaticStateFactory struct {
	sessPointer *campaign.Session
	images      assets.Images
	box         gui_helpers.Box
}

func NewCanonTowerDefenseStaticStateFactory(sesPointer *campaign.Session, images assets.Images) CanonTowerDefenseStaticStateFactory {
	return CanonTowerDefenseStaticStateFactory{
		sessPointer: sesPointer,
		images:      images,
		box:         gui_helpers.NewBox(images.Box, boxBorder, boxScale),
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
	return battle_state.NewBattleState(sgs.sessPointer, level, sgs.images.Money, sgs.images.Buildings)
}

func (sgs CanonTowerDefenseStaticStateFactory) levelSelection() states.State {
	return level_selection.NewLevelSelection(sgs.sessPointer, sgs.images.Buildings, sgs.images.Money, sgs.images.Button)
}

func (sgs CanonTowerDefenseStaticStateFactory) shop() states.State {
	return shop.NewShop(sgs.sessPointer, data.HardcodedShopCatalog{}, sgs.images.Money, sgs.box, sgs.images.Button)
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
	return confirm_state.NewConfirmState(sgs.box, sgs.images.Button, question, onConfirm)
}
