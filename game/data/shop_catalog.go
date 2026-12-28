package data

import "canon-tower-defense/game/campaign"

type HardcodedShopCatalog struct{}

func (h HardcodedShopCatalog) Offers() []campaign.ShopOffer {
	offers := []campaign.ShopOffer{
		{Template: SlimeTemplate(), Price: 1, RequiredLevel: 0},
		{Template: SerpentFlyTemplate(), Price: 2, RequiredLevel: 1},
		{Template: LizardFolkTemplate(), Price: 5, RequiredLevel: 2},
		{Template: MedusaTemplate(), Price: 15, RequiredLevel: 3},
		{Template: BeholderTemplate(), Price: 200, RequiredLevel: 50},
	}
	return offers
}
