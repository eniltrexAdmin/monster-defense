package shop

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/shared"
	"canon-tower-defense/game/campaign"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

const (
	shopBoxMargin       = 20
	boxYMargin          = 60
	shopBoxInnerContent = 40
	listTop             = 100

	titleScale = 2
)

// Shop lists the monsters the player can buy (the catalog unlocked by the levels won).
// Tapping one asks for confirmation; BACK returns to the level selection.
type Shop struct {
	session               *campaign.Session
	offers                []*ebitenShopOffer
	box                   gui_helpers.Box
	back                  *gui_helpers.Button
	mc                    shared.MoneyCounter
	title                 *ebiten_sprite.EbitenSprite
	boxFactory            *gui_helpers.BoxFactory
	buttonFactory         *gui_helpers.ButtonFactory
	quantityButtonFactory *gui_helpers.ButtonFactory
	shopIcons             assets.ShopIcons
}

func NewShop(
	session *campaign.Session,
	catalog campaign.ShopCatalog,
	boxFactory *gui_helpers.BoxFactory,
	buttonFactory *gui_helpers.ButtonFactory,
	quantityButtonFactory *gui_helpers.ButtonFactory,
	shopIcons assets.ShopIcons,
) *Shop {
	catalogOffers := catalog.Offers()

	shopTitleBg := assets.DecodeImage(assets.ShopTitle)
	titleSprite := ebiten_sprite.NewFromCentralPointScaleImage(constants.ScreenWidth/2, boxYMargin, shopTitleBg, 120)

	offerBgImage := assets.DecodeImage(assets.OfferBackground)
	offerTitleImage := assets.DecodeImage(assets.PriceBanner)

	offers := make([]*ebitenShopOffer, 0, len(catalogOffers))
	for i, offer := range catalogOffers {
		offers = append(offers,
			newEbitenShopOffer(offer, i, session.IsUnlocked(offer), offerBgImage, offerTitleImage, shopIcons.Money),
		)
	}

	boxBottom := constants.ScreenHeight - boxYMargin

	return &Shop{
		session: session,
		offers:  offers,
		box: boxFactory.NewBox(image.Rect(
			shopBoxMargin, shopBoxMargin,
			constants.ScreenWidth-shopBoxMargin, boxBottom)),
		back:                  buttonFactory.NewBackButton(shopBoxInnerContent, float64(boxBottom)-60.0),
		mc:                    shared.NewMoneyCounter(shopIcons.Money),
		title:                 titleSprite,
		buttonFactory:         buttonFactory,
		boxFactory:            boxFactory,
		quantityButtonFactory: quantityButtonFactory,
		shopIcons:             shopIcons,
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
		if offer.contains(p) && s.session.CanBuy(offer.offer, 1) {
			stack.Push(newConfirmState(s.boxFactory, s.buttonFactory, s.quantityButtonFactory, s.shopIcons, s.session, offer.offer))
			return nil
		}
	}
	return nil
}

func (s *Shop) Draw(screen *ebiten.Image) {
	s.box.Draw(screen)
	s.drawTitle(screen)
	for _, offer := range s.offers {
		offer.draw(screen, s.session.CanAfford(offer.offer, 1))
	}

	s.back.Draw(screen)
	s.mc.Draw(screen, s.session.CurrentMoney)
}

func (s *Shop) drawTitle(screen *ebiten.Image) {
	s.title.Draw(screen)
	gui_helpers.DrawTextCentered(screen, "SHOP", basicfont.Face7x13, titleScale, s.title.GetRectangle(), color.White)
}
