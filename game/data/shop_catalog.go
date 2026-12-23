package data

import "canon-tower-defense/game/campaign"

type HardcodedShopCatalog struct{}

func (h HardcodedShopCatalog) UnlockedOffers(completedLevel int) []campaign.ShopOffer {
	return nil
}
