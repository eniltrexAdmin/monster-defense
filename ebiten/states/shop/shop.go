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
	shopBoxMargin       = 20  // screen left around the box
	boxBottomMargin     = 60  // leaves room below for the money counter
	shopBoxInnerContent = 40  // offers and BACK start inside the box frame
	listTop             = 100 // the title goes above

	titleScale = 3
)

// Shop lists the monsters the player can buy (the catalog unlocked by the levels won).
// Tapping one asks for confirmation; BACK returns to the level selection.
type Shop struct {
	session       *campaign.Session
	offers        []*ebitenShopOffer
	box           gui_helpers.Box
	back          *gui_helpers.Button
	mc            shared.MoneyCounter
	boxFactory    *gui_helpers.BoxFactory
	buttonFactory *gui_helpers.ButtonFactory
}

func NewShop(
	session *campaign.Session,
	catalog campaign.ShopCatalog,
	moneyImage *ebiten.Image,
	boxFactory *gui_helpers.BoxFactory,
	buttonFactory *gui_helpers.ButtonFactory,
) *Shop {
	catalogOffers := catalog.Offers(session.HighestCompletedLevel())

	//shopTitleBg := assets.DecodeImage(assets.ShopTitle)

	offerBgImage := assets.DecodeImage(assets.OfferBackground)
	offerTitleImage := assets.DecodeImage(assets.PriceBanner)

	offers := make([]*ebitenShopOffer, 0, len(catalogOffers))
	for i, offer := range catalogOffers {
		offers = append(offers, newEbitenShopOffer(offer, i, offerBgImage, offerTitleImage, moneyImage))
	}

	boxBottom := constants.ScreenHeight - boxBottomMargin

	return &Shop{
		session: session,
		offers:  offers,
		box: boxFactory.NewBox(image.Rect(
			shopBoxMargin, shopBoxMargin,
			constants.ScreenWidth-shopBoxMargin, boxBottom)),
		back:          buttonFactory.NewBackButton(shopBoxInnerContent, float64(boxBottom)-60.0),
		mc:            shared.NewMoneyCounter(moneyImage),
		buttonFactory: buttonFactory,
		boxFactory:    boxFactory,
	}
}

func (s *Shop) Debug() string {
	return "Shop State"
}

func (s *Shop) Update(stack *states.StateStack, keys []ebiten.Key) error {
	stroke, pressed := ebiten_sprite.EbitenStrokeStarted()
	if !pressed {
		return nil
	}
	p := stroke.CurrentPosition()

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
	stack.Push(newConfirmState(s.boxFactory, s.buttonFactory, question, onConfirm))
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
		offer.draw(screen)
	}

	s.back.Draw(screen)
	s.mc.Draw(screen, s.session.CurrentMoney)
}
