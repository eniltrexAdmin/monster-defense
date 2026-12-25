package campaign

import (
	"canon-tower-defense/game/monster"
	"fmt"
)

type ShopOffer struct {
	Template monster.Template
	Price    Money
	Available bool
}

type ShopCatalog interface {
	Offers(completedLevel int) []ShopOffer
}

// BuyMonster pays the offer's price and adds one monster of it to the player pool.
// It fails, and nothing changes, if there isn't enough money.
func (s *Session) BuyMonster(offer ShopOffer) error {
	if s.CurrentMoney < offer.Price {
		return fmt.Errorf("not enough money")
	}
	s.CurrentMoney -= offer.Price
	s.PlayerMonsters.AddMonsters(offer.Template, 1)
	return nil
}
