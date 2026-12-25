package shop

import (
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_monster"
	"canon-tower-defense/game/campaign"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

const (
	offerSize      = 108.0 // 72px image at 2x
	bannerWidth    = 88.0  // 88px image at 1.5x
	moneyIconSize  = 24.0
	offerTextScale = 1
	priceOffsetY   = -5

	offersPerRow   = 3
	offerGap       = 20
	offerRowHeight = offerSize + offerGap*2 // box + banner + space
)

type ebitenShopOffer struct {
	offer          campaign.ShopOffer
	idleSprite     *ebiten_sprite.EbitenAnimatedSprite
	background     ebiten_sprite.EbitenSprite
	banner         ebiten_sprite.EbitenSprite
	moneyIcon      ebiten_sprite.EbitenSprite
	priceLabelArea image.Rectangle
}

func newEbitenShopOffer(
	offer campaign.ShopOffer,
	order int,
	backgroundImage, bannerImage, moneyImage *ebiten.Image) *ebitenShopOffer {

	x := shopBoxInnerContent + float64(order%offersPerRow)*(offerSize+offerGap)
	y := listTop + float64(order/offersPerRow)*offerRowHeight

	centerX, centerY := x+offerSize/2, y+offerSize/2

	images := ebiten_monster.LoadMonsterImagesByName(offer.Template.Name)
	idle := ebiten_sprite.NewFromCentralPoint(centerX, centerY, images.Idle, 1, 0.1)
	idle.SetDirectionRow(ebiten_sprite.FacingDown)

	backgroundSprite := ebiten_sprite.NewFromTopLeftCornerScaleImage(x, y, backgroundImage, offerSize)
	bannerSprite := ebiten_sprite.NewFromTopLeftCornerScaleImage(
		centerX-bannerWidth/2, y+offerSize-20, bannerImage, bannerWidth)
	priceLabelArea := bannerSprite.GetRectangle().Add(image.Pt(0, priceOffsetY))
	moneyY := float64(priceLabelArea.Min.Y) + (float64(priceLabelArea.Dy())-moneyIconSize)/2
	moneySprite := ebiten_sprite.NewFromTopLeftCornerScaleImage(
		centerX-30, moneyY, moneyImage, moneyIconSize)

	return &ebitenShopOffer{
		offer:          offer,
		idleSprite:     &idle,
		background:     backgroundSprite,
		banner:         bannerSprite,
		moneyIcon:      moneySprite,
		priceLabelArea: priceLabelArea,
	}
}

func (o *ebitenShopOffer) contains(p image.Point) bool {
	return o.background.InBounds(p) || o.banner.InBounds(p)
}

func (o *ebitenShopOffer) draw(screen *ebiten.Image) {
	o.background.Draw(screen)
	o.idleSprite.Draw(screen)
	o.banner.Draw(screen)
	o.moneyIcon.Draw(screen)
	gui_helpers.DrawTextCentered(screen, fmt.Sprintf("%d", o.offer.Price),
		basicfont.Face7x13, offerTextScale, o.priceLabelArea, color.White)
}
