package shop

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/shared"
	"canon-tower-defense/game/campaign"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

const (
	listMargin  = 20  // left/right margin of the list
	listTop     = 80  // the title goes above
	offerHeight = 100 // height of each row
	offerGap    = 10

	titleScale = 3
)

// Shop lists the monsters the player can buy (the catalog unlocked by the levels won).
// Tapping one asks for confirmation; BACK returns to the level selection.
type Shop struct {
	session *campaign.Session
	offers  []*ebitenShopOffer
	box     gui_helpers.Box
	back    *gui_helpers.Button
	mc      shared.MoneyCounter
}

func NewShop(
	session *campaign.Session,
	catalog campaign.ShopCatalog,
	moneyImage *ebiten.Image,
	box gui_helpers.Box,
	buttonImages assets.ButtonImages,
) *Shop {
	unlocked := catalog.UnlockedOffers(session.HighestCompletedLevel())

	offers := make([]*ebitenShopOffer, 0, len(unlocked))
	for i, offer := range unlocked {
		top := listTop + i*(offerHeight+offerGap)
		rect := image.Rect(listMargin, top, constants.ScreenWidth-listMargin, top+offerHeight)
		offers = append(offers, newEbitenShopOffer(offer, rect))
	}

	_, backHeight := gui_helpers.ButtonSize(buttonImages)
	backTop := constants.ScreenHeight - listMargin - backHeight
	return &Shop{
		session: session,
		offers:  offers,
		box:     box,
		back:    gui_helpers.NewButton(buttonImages, listMargin, backTop, "BACK"),
		mc:      shared.NewMoneyCounter(moneyImage),
	}
}

func (s *Shop) Debug() string {
	return "Shop State"
}

func (s *Shop) Update(stack *states.StateStack, keys []ebiten.Key) error {
	for _, offer := range s.offers {
		offer.update()
	}

	stroke, pressed := ebiten_sprite.EbitenStrokeStarted()
	if !pressed {
		return nil
	}
	p := image.Pt(stroke.CurrentPosition())

	if s.back.Contains(p) {
		stack.Pop()
		return nil
	}
	for _, offer := range s.offers {
		if offer.contains(p) {
			s.confirmBuy(stack, offer.offer)
			return nil
		}
	}
	return nil
}

func (s *Shop) confirmBuy(stack *states.StateStack, offer campaign.ShopOffer) {
	question := fmt.Sprintf("Buy %s for %d?", offer.Template.Name, offer.Price)
	onConfirm := func() error {
		return s.session.BuyMonster(offer)
	}
	stack.Push(stack.StateFactory.Create(states.ConfirmStateName, question, onConfirm))
}

// owned is how many monsters of that template the player already has.
func (s *Shop) owned(name string) int {
	for _, am := range s.session.PlayerMonsters.AvailableMonsters {
		if am.Template().Name == name {
			return am.Available()
		}
	}
	return 0
}

func (s *Shop) Draw(screen *ebiten.Image) {
	title := image.Rect(0, 0, constants.ScreenWidth, listTop)
	gui_helpers.DrawTextCentered(screen, "SHOP", basicfont.Face7x13, titleScale, title, color.White)

	for _, offer := range s.offers {
		offer.draw(screen, s.box, s.owned(offer.offer.Template.Name))
	}

	s.back.Draw(screen)
	s.mc.Draw(screen, s.session.CurrentMoney)
}
