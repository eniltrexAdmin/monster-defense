package data

import "canon-tower-defense/game/campaign"

type HardcodedShopCatalog struct{}

func (h HardcodedShopCatalog) Offers(highestCompleted int) []campaign.ShopOffer {
	offers := []campaign.ShopOffer{
		{Template: SlimeTemplate(), Price: 1, Available: highestCompleted > 0},
		{Template: MedusaTemplate(), Price: 6, Available: highestCompleted > 1},
		{Template: DjinnTemplate(), Price: 10, Available: highestCompleted > 1},
		{Template: DragonTemplate(), Price: 300, Available: highestCompleted > 5},
	}
	return offers
}
