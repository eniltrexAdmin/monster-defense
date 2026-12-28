package shop

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_monster"
	"canon-tower-defense/ebiten/states/shared"
	"canon-tower-defense/game/campaign"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

const (
	dialogWidth   = 320
	dialogHeight  = 240
	dialogPadding = 20 // space inside the frame

	nameHeight = 24
	statHeight = 24
	rowGap     = 10

	confirmButtonWidth  = 105.0
	confirmButtonHeight = confirmButtonWidth / gui_helpers.ButtonAspectRatio // 35

	// the image is 64x32, but the button only takes the middle 36px: 14 are empty on each side.
	quantityButtonWidth  = 64.0
	quantityButtonMargin = 14
	quantityHeight       = 32

	statIconSize = 32.0

	nameTextScale   = 2
	dialogTextScale = 1.5
)

var (
	overlayColor = color.RGBA{A: 160} // darkens the state below
)

// ConfirmState is a modal: pushed on top of another state, it asks a question with YES and NO.
// YES runs onConfirm: if it fails, the error is shown with an OK button instead.
// Closing pops it, back to the state below (which is still drawn underneath).
type ConfirmState struct {
	session      *campaign.Session
	offer        campaign.ShopOffer
	quantity     int
	box          gui_helpers.Box
	nameArea     image.Rectangle
	sprite       ebiten_sprite.EbitenAnimatedSprite
	hp, attack   shared.IconLabel
	minus, plus  *gui_helpers.Button
	quantityArea image.Rectangle
	no, yes      *gui_helpers.Button
	moneyImage   *ebiten.Image
	price        shared.IconLabel
}

func newConfirmState(
	boxFactory *gui_helpers.BoxFactory,
	buttonFactory *gui_helpers.ButtonFactory,
	quantityButtonFactory *gui_helpers.ButtonFactory,
	icons assets.ShopIcons,
	session *campaign.Session,
	offer campaign.ShopOffer,
) *ConfirmState {
	// Centred on the screen.
	box := boxFactory.NewBox(image.Rect(
		(constants.ScreenWidth-dialogWidth)/2,
		(constants.ScreenHeight-dialogHeight)/2,
		(constants.ScreenWidth+dialogWidth)/2,
		(constants.ScreenHeight+dialogHeight)/2,
	))
	inner := box.Rect.Inset(dialogPadding)

	// row is a line of the dialog, as wide as the inside of the box.
	row := func(top, height int) image.Rectangle {
		return image.Rect(inner.Min.X, top, inner.Max.X, top+height)
	}

	// Name at the top; the rest is placed from the bottom up.
	nameArea := row(inner.Min.Y, nameHeight)
	buttonsY := inner.Max.Y - int(confirmButtonHeight)
	quantityRow := row(buttonsY-rowGap-quantityHeight, quantityHeight)
	attackArea := row(quantityRow.Min.Y-rowGap-statHeight, statHeight)
	hpArea := row(attackArea.Min.Y-statHeight, statHeight)

	// "-" at the left end of the row, "+" at the right end, the text between them.
	quantityY := float64(quantityRow.Min.Y)
	minus := quantityButtonFactory.NewButton(
		float64(inner.Min.X-quantityButtonMargin), quantityY, "-", quantityButtonWidth)
	plus := quantityButtonFactory.NewButton(
		float64(inner.Max.X+quantityButtonMargin)-quantityButtonWidth, quantityY, "+", quantityButtonWidth)

	quantityArea := quantityRow
	quantityArea.Min.X = minus.Rect().Max.X - quantityButtonMargin
	quantityArea.Max.X = plus.Rect().Min.X + quantityButtonMargin

	// The monster goes in the middle of the space left.
	spriteX := float64(inner.Min.X+inner.Max.X) / 2
	spriteY := float64(nameArea.Max.Y+hpArea.Min.Y) / 2
	images := ebiten_monster.LoadMonsterImagesByName(offer.Template.Name)
	sprite := ebiten_sprite.NewFromCentralPoint(spriteX, spriteY, images.Idle, 1, 0.1)
	sprite.SetDirectionRow(ebiten_sprite.FacingDown)

	hpText := fmt.Sprintf("HP: %d", offer.Template.HealthPoints)
	attackText := fmt.Sprintf("Attack: %d", offer.Template.Attack)

	no := buttonFactory.NewButton(float64(inner.Min.X), float64(buttonsY), "NO", confirmButtonWidth)
	yes := buttonFactory.NewButton(float64(inner.Max.X)-confirmButtonWidth, float64(buttonsY), "", confirmButtonWidth)

	return &ConfirmState{
		session:      session,
		offer:        offer,
		box:          box,
		nameArea:     nameArea,
		sprite:       sprite,
		hp:           shared.NewIconLabel(hpText, hpArea, icons.Hp, statIconSize, dialogTextScale),
		attack:       shared.NewIconLabel(attackText, attackArea, icons.Attack, statIconSize, dialogTextScale),
		minus:        minus,
		plus:         plus,
		quantityArea: quantityArea,
		quantity:     1,
		price:        shared.NewMoneyLabel(offer.PriceFor(1), yes.Rect(), icons.Money, dialogTextScale),
		no:           no,
		yes:          yes,
		moneyImage:   icons.Money,
	}
}

func (c *ConfirmState) setQuantity(quantity int) {
	if !c.session.CanBuy(c.offer, quantity) {
		return
	}
	c.quantity = quantity
	c.price = shared.NewMoneyLabel(c.offer.PriceFor(quantity), c.yes.Rect(), c.moneyImage, dialogTextScale)
}

func (c *ConfirmState) Debug() string {
	return "Confirm State"
}

func (c *ConfirmState) Update(stack *states.StateStack, keys []ebiten.Key) error {
	c.sprite.Update()
	stroke, pressed := ebiten_sprite.EbitenStrokeStarted()
	if !pressed {
		return nil
	}
	p := stroke.CurrentPosition()

	switch {
	case c.minus.Contains(p):
		c.setQuantity(c.quantity - 1)
	case c.plus.Contains(p):
		c.setQuantity(c.quantity + 1)
	case c.yes.Contains(p):
		if err := c.session.BuyMonster(c.offer, c.quantity); err != nil {
			return err
		}
		stack.Pop()
	case c.no.Contains(p):
		stack.Pop()
	}
	return nil
}

func (c *ConfirmState) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, constants.ScreenWidth, constants.ScreenHeight, overlayColor, false)

	c.box.Draw(screen)
	gui_helpers.DrawTextCentered(screen, c.offer.Template.Name, basicfont.Face7x13, nameTextScale, c.nameArea, color.White)
	c.sprite.Draw(screen)
	c.hp.Draw(screen, color.White)
	c.attack.Draw(screen, color.White)

	owned := c.session.PlayerMonsters.Count(c.offer.Template.Name)
	label := fmt.Sprintf("buy: %d (owned: %d)", c.quantity, owned)
	gui_helpers.DrawTextCentered(screen, label, basicfont.Face7x13, dialogTextScale, c.quantityArea, color.White)
	c.minus.SetDisabled(!c.session.CanBuy(c.offer, c.quantity-1))
	c.plus.SetDisabled(!c.session.CanBuy(c.offer, c.quantity+1))
	c.minus.Draw(screen)
	c.plus.Draw(screen)

	c.yes.Draw(screen)
	c.no.Draw(screen)
	c.price.Draw(screen, color.White)
}
