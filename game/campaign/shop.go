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

func (o ShopOffer) PriceFor(quantity int) Money {
	return o.Price * Money(quantity)
}

type ShopCatalog interface {
	Offers() []ShopOffer
}

// BuyMonster pays the offer's price and adds one monster of it to the player pool.
// It fails, and nothing changes, if there isn't enough money.
func (s *Session) BuyMonster(offer ShopOffer, quantity int) error {
	if !s.CanBuy(offer, quantity) {
		return fmt.Errorf("can't buy %d %s", quantity, offer.Template.Name)
	}
	if err := s.PlayerMonsters.AddMonsters(offer.Template, quantity); err != nil {
		return err
	}
	s.CurrentMoney -= offer.PriceFor(quantity)
	return nil
}

func (s *Session) IsUnlocked(offer ShopOffer) bool {
	return s.HighestCompletedLevel() >= offer.RequiredLevel
}

func (s *Session) CanAfford(offer ShopOffer, quantity int) bool {
	return s.CurrentMoney >= offer.PriceFor(quantity)
}

func (s *Session) CanBuy(offer ShopOffer, quantity int) bool {
	return quantity > 0 &&
		s.IsUnlocked(offer) &&
		s.CanAfford(offer, quantity) &&
		s.PlayerMonsters.HasRoomFor(offer.Template.Name)
}
