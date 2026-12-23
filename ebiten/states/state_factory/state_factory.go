package state_factory

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state"
	"canon-tower-defense/ebiten/states/level_selection"
	"canon-tower-defense/ebiten/states/shop"
	"canon-tower-defense/game/campaign"
	"fmt"
)

type CanonTowerDefenseStaticStateFactory struct {
	sessPointer *campaign.Session
	images      assets.Images
}

func NewCanonTowerDefenseStaticStateFactory(sesPointer *campaign.Session, images assets.Images) CanonTowerDefenseStaticStateFactory {
	return CanonTowerDefenseStaticStateFactory{sessPointer: sesPointer, images: images}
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
	return shop.NewShop(sgs.sessPointer, sgs.images.Money)
}
