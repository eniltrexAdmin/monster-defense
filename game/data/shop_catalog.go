package data

import "canon-tower-defense/game/session"

type HardcodedShopCatalog struct{}

func (h HardcodedShopCatalog) UnlockedOffers(completedLevel int) []session.ShopOffer {
	return nil
}
