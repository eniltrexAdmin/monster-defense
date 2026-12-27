package data

import "canon-tower-defense/game/campaign"

type HardcodedShopCatalog struct{}

func (h HardcodedShopCatalog) Offers() []campaign.ShopOffer {
	offers := []campaign.ShopOffer{
		{Template: SlimeTemplate(), Price: 1, RequiredLevel: 0},
		{Template: SerpentFlyTemplate(), Price: 2, RequiredLevel: 1},
		{Template: LizardFolkTemplate(), Price: 5, RequiredLevel: 2},
		{Template: MedusaTemplate(), Price: 10, RequiredLevel: 3},
		{Template: BeholderTemplate(), Price: 100, RequiredLevel: 4},
	}
	return offers
}
