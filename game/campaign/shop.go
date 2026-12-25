package campaign

import (
	"canon-tower-defense/game/monster"
	"fmt"
)

type ShopOffer struct {
	Template      monster.Template
	Price         Money
	RequiredLevel int
}

type ShopCatalog interface {
	Offers() []ShopOffer
}

// BuyMonster pays the offer's price and adds one monster of it to the player pool.
// It fails, and nothing changes, if there isn't enough money.
func (s *Session) BuyMonster(offer ShopOffer) error {
	if !s.CanBuy(offer) {
		return fmt.Errorf("can't buy %s", offer.Template.Name)
	}
	s.CurrentMoney -= offer.Price
	s.PlayerMonsters.AddMonsters(offer.Template, 1)
	return nil
}

func (s *Session) IsUnlocked(offer ShopOffer) bool {
	return s.HighestCompletedLevel() >= offer.RequiredLevel
}

func (s *Session) CanAfford(offer ShopOffer) bool {
	return s.CurrentMoney >= offer.Price
}

func (s *Session) CanBuy(offer ShopOffer) bool {
	return s.IsUnlocked(offer) && s.CanAfford(offer)
}
