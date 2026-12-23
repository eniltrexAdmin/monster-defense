package campaign

import (
	"canon-tower-defense/game/monster"
)

type ShopOffer struct {
	Template monster.Template
	Price    Money
}

type ShopCatalog interface {
	UnlockedOffers(completedLevel int) []ShopOffer
}

func (s *Session) BuyMonster(offer ShopOffer) error {

	return nil
}
