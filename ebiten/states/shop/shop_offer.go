package shop

import (
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_monster"
	"canon-tower-defense/ebiten/states/shared"
	"canon-tower-defense/game/campaign"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
)

const (
	offerSize      = 108.0 // 72px image at 2x
	bannerWidth    = 88.0  // 88px image at 1.5x
	offerTextScale = 1
	priceOffsetY   = -5

	offersPerRow   = 3
	offerGap       = 20
	offerRowHeight = offerSize + offerGap*2 // box + banner + space
)

type ebitenShopOffer struct {
	offer      campaign.ShopOffer
	card       *ebiten.Image
	priceLabel shared.MoneyLabel
}

func newEbitenShopOffer(
	offer campaign.ShopOffer,
	order int,
	unlocked bool,
	backgroundImage, bannerImage, moneyImage *ebiten.Image,
) *ebitenShopOffer {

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

	card := ebiten.NewImageWithOptions(backgroundSprite.GetRectangle().Union(bannerSprite.GetRectangle()), nil)
	backgroundSprite.Draw(card)
	idle.Draw(card)
	bannerSprite.Draw(card)

	if !unlocked {
		card = newGreyCard(card)
		drawStamp(card, newLevelStamp(offer.RequiredLevel), centerX, centerY)
	}

	return &ebitenShopOffer{
		offer:      offer,
		card:       card,
		priceLabel: shared.NewMoneyLabel(offer.Price, priceLabelArea, moneyImage, offerTextScale),
	}
}

func (o *ebitenShopOffer) contains(p image.Point) bool {
	return p.In(o.card.Bounds())
}

func newGreyCard(card *ebiten.Image) *ebiten.Image {
	grey := ebiten.NewImageWithOptions(card.Bounds(), nil)

	var c colorm.ColorM
	c.ChangeHSV(0, 0, 0.5) // no saturation, half the brightness
	op := &colorm.DrawImageOptions{}
	op.GeoM.Translate(float64(card.Bounds().Min.X), float64(card.Bounds().Min.Y))
	colorm.DrawImage(grey, card, c, op)

	return grey
}

func (o *ebitenShopOffer) draw(screen *ebiten.Image, affordable bool) {
	var priceColor color.Color = color.White
	if !affordable {
		priceColor = stampColor
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(o.card.Bounds().Min.X), float64(o.card.Bounds().Min.Y))
	screen.DrawImage(o.card, op)
	o.priceLabel.Draw(screen, priceColor)
}
