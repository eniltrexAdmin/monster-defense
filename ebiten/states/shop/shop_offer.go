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
	offerSpriteWidth = 100 // the left part of the row, where the monster is
	offerTextScale   = 1.5
)

// ebitenShopOffer is one row of the shop list: the monster's idle animation, its name,
// how many the player owns, and the price.
type ebitenShopOffer struct {
	offer  campaign.ShopOffer
	rect   image.Rectangle
	sprite *ebiten_sprite.EbitenAnimatedSprite

}

func newEbitenShopOffer(offer campaign.ShopOffer, rect image.Rectangle) *ebitenShopOffer {
	images := ebiten_monster.LoadMonsterImagesByName(offer.Template.Name)
	centerX := float64(rect.Min.X + offerSpriteWidth/2)
	centerY := float64(rect.Min.Y + rect.Dy()/2)
	sprite := ebiten_sprite.NewFromCentralPoint(centerX, centerY, images.Idle, 1, 0.1)
	sprite.SetDirectionRow(ebiten_sprite.FacingDown)
	return &ebitenShopOffer{
		offer:  offer,
		rect:   rect,
		sprite: &sprite,
	}
}

func (o *ebitenShopOffer) contains(p image.Point) bool {
	return p.In(o.rect)
}

func (o *ebitenShopOffer) update() {
	o.sprite.Update()
}

func (o *ebitenShopOffer) draw(screen *ebiten.Image, box gui_helpers.Box, owned int) {
	box.Draw(screen, o.rect)
	o.sprite.Draw(screen)

	// The text goes right of the sprite: name and owned on the top half, price on the bottom half.
	textLeft := o.rect.Min.X + offerSpriteWidth
	middleY := o.rect.Min.Y + o.rect.Dy()/2
	top := image.Rect(textLeft, o.rect.Min.Y, o.rect.Max.X, middleY)
	bottom := image.Rect(textLeft, middleY, o.rect.Max.X, o.rect.Max.Y)

	label := fmt.Sprintf("%s (owned: %d)", o.offer.Template.Name, owned)
	gui_helpers.DrawTextCentered(screen, label, basicfont.Face7x13, offerTextScale, top, color.White)
	price := fmt.Sprintf("price: %d", o.offer.Price)
	gui_helpers.DrawTextCentered(screen, price, basicfont.Face7x13, offerTextScale, bottom, color.White)
}
