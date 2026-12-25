package data

import "canon-tower-defense/game/campaign"

type HardcodedShopCatalog struct{}

func (h HardcodedShopCatalog) Offers() []campaign.ShopOffer {
	offers := []campaign.ShopOffer{
		{Template: SlimeTemplate(), Price: 1, RequiredLevel: 0},
		{Template: MedusaTemplate(), Price: 6, RequiredLevel: 1},
		{Template: DjinnTemplate(), Price: 10, RequiredLevel: 2},
		{Template: DragonTemplate(), Price: 300, RequiredLevel: 10},
	}
	return offers
}
