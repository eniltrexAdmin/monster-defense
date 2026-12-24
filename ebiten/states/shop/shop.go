package shop

import (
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
	boxMargin       = 20 // screen left around the box
	boxBottomMargin = 60 // leaves room below for the money counter
	listMargin      = 40 // offers and BACK start inside the box frame
	listTop         = 80 // the title goes above
	offerHeight     = 110
	offerGap        = 10

	backWidth  = 120.0
	backHeight = backWidth / gui_helpers.ButtonAspectRatio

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
	boxFactory *gui_helpers.BoxFactory,
	buttonFactory *gui_helpers.ButtonFactory,
) *Shop {
	unlocked := catalog.UnlockedOffers(session.HighestCompletedLevel())

	offers := make([]*ebitenShopOffer, 0, len(unlocked))
	for i, offer := range unlocked {
		top := listTop + i*(offerHeight+offerGap)
		rect := image.Rect(listMargin, top, constants.ScreenWidth-listMargin, top+offerHeight)
		offers = append(offers, newEbitenShopOffer(offer, rect, buttonFactory))
	}

	boxBottom := constants.ScreenHeight - boxBottomMargin

	return &Shop{
		session: session,
		offers:  offers,
		box: boxFactory.NewBox(image.Rect(
			boxMargin, boxMargin,
			constants.ScreenWidth-boxMargin, boxBottom)),
		back: buttonFactory.NewButton(
			listMargin, float64(boxBottom)-listMargin/2-backHeight, "BACK", backWidth),
		mc: shared.NewMoneyCounter(moneyImage),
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
	s.box.Draw(screen)
	title := image.Rect(0, 0, constants.ScreenWidth, listTop+40)
	gui_helpers.DrawTextCentered(screen, "SHOP", basicfont.Face7x13, titleScale, title, color.White)

	for _, offer := range s.offers {
		offer.draw(screen, s.owned(offer.offer.Template.Name))
	}

	s.back.Draw(screen)
	s.mc.Draw(screen, s.session.CurrentMoney)
}
