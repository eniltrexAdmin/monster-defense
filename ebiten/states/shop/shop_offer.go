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
	offerSpriteWidth = 100 // the left column of the row: monster on top, BUY below
	offerTextScale   = 1.5
	buyButtonWidth   = 90.0
	buyButtonHeight  = buyButtonWidth / gui_helpers.ButtonAspectRatio // 30
	textLineGap      = 4                                              // space between the name line and the price line
	buttonGap        = 8                                              // space between the price line and the BUY button
	spriteOffsetY    = 0                                              // nudges the monster down (positive) or up (negative) from the row's centre
)

// ebitenShopOffer is one row of the shop list: the monster's idle animation, its name,
// how many the player owns, and the price.
type ebitenShopOffer struct {
	offer        campaign.ShopOffer
	rect         image.Rectangle
	hover        bool
	idleSprite   *ebiten_sprite.EbitenAnimatedSprite
	activeSprite *ebiten_sprite.EbitenAnimatedSprite
	button       *gui_helpers.Button
	nameArea     image.Rectangle // name and owned, at the sprite's height
	priceArea    image.Rectangle // price, one line below
}

func newEbitenShopOffer(offer campaign.ShopOffer, rect image.Rectangle, bf *gui_helpers.ButtonFactory) *ebitenShopOffer {
	rowCenterY := rect.Min.Y + rect.Dy()/2

	// Left column: the monster, centred on the row.
	spriteCenterX := float64(rect.Min.X + offerSpriteWidth/2)
	spriteCenterY := float64(rowCenterY + spriteOffsetY)

	images := ebiten_monster.LoadMonsterImagesByName(offer.Template.Name)
	idle := ebiten_sprite.NewFromCentralPoint(spriteCenterX, spriteCenterY, images.Idle, 1, 0.1)
	idle.SetDirectionRow(ebiten_sprite.FacingDown)
	active := ebiten_sprite.NewFromCentralPoint(spriteCenterX, spriteCenterY, images.Attack, 1, 0.1)
	active.SetDirectionRow(ebiten_sprite.FacingDown)

	// Right column: name, price and BUY stacked as one block, centred on the row.
	_, textHeight := gui_helpers.TextSize(basicfont.Face7x13, "Ag")
	lineHeight := int(textHeight * offerTextScale)
	blockHeight := lineHeight + textLineGap + lineHeight + buttonGap + int(buyButtonHeight)

	textLeft := rect.Min.X + offerSpriteWidth
	blockTop := rowCenterY - blockHeight/2

	nameArea := image.Rect(textLeft, blockTop, rect.Max.X, blockTop+lineHeight)
	priceArea := nameArea.Add(image.Pt(0, lineHeight+textLineGap))

	// The texts are centred horizontally in the right column, so the button is too.
	columnCenterX := float64(textLeft+rect.Max.X) / 2
	button := bf.NewButton(
		columnCenterX-buyButtonWidth/2, float64(priceArea.Max.Y+buttonGap),
		"BUY", buyButtonWidth)

	return &ebitenShopOffer{
		offer:        offer,
		rect:         rect,
		idleSprite:   &idle,
		activeSprite: &active,
		button:       button,
		nameArea:     nameArea,
		priceArea:    priceArea,
	}
}

func (o *ebitenShopOffer) contains(p image.Point) bool {
	return o.button.Contains(p)
}

func (o *ebitenShopOffer) update() {
	o.hover = image.Pt(ebiten.CursorPosition()).In(o.rect)
	o.currentSprite().Update()
}

func (o *ebitenShopOffer) currentSprite() *ebiten_sprite.EbitenAnimatedSprite {
	if o.hover {
		return o.activeSprite
	}
	return o.idleSprite
}

func (o *ebitenShopOffer) draw(screen *ebiten.Image, owned int) {
	o.currentSprite().Draw(screen)

	label := fmt.Sprintf("%s (owned: %d)", o.offer.Template.Name, owned)
	gui_helpers.DrawTextCentered(screen, label, basicfont.Face7x13, offerTextScale, o.nameArea, color.White)
	price := fmt.Sprintf("price: %d", o.offer.Price)
	gui_helpers.DrawTextCentered(screen, price, basicfont.Face7x13, offerTextScale, o.priceArea, color.White)

	o.button.Draw(screen)
}
