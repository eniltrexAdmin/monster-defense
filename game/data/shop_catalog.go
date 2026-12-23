package data

import "canon-tower-defense/game/campaign"

type HardcodedShopCatalog struct{}

// UnlockedOffers returns what the shop sells, given the highest level won (0 if none).
// Unlocks add up: slimes are always there, medusas once level 2 is won.
// A level that unlocks nothing just doesn't add an `if`.
func (h HardcodedShopCatalog) UnlockedOffers(highestCompleted int) []campaign.ShopOffer {
	offers := []campaign.ShopOffer{
		{Template: SlimeTemplate(), Price: 1},
	}
	if highestCompleted >= 2 {
		offers = append(offers, campaign.ShopOffer{Template: MedusaTemplate(), Price: 6})
	}
	return offers
}
