package shop

import (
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

	nameHeight  = 24
	ownedHeight = 20
	ownedGap    = 10 // space between "owned" and the buttons

	confirmButtonWidth  = 105.0
	confirmButtonHeight = confirmButtonWidth / gui_helpers.ButtonAspectRatio // 35

	nameTextScale  = 2
	ownedTextScale = 1.5
	priceTextScale = 1.5
)

var overlayColor = color.RGBA{A: 160} // darkens the state below

// ConfirmState is a modal: pushed on top of another state, it asks a question with YES and NO.
// YES runs onConfirm: if it fails, the error is shown with an OK button instead.
// Closing pops it, back to the state below (which is still drawn underneath).
type ConfirmState struct {
	box       gui_helpers.Box
	name      string
	nameArea  image.Rectangle
	sprite    ebiten_sprite.EbitenAnimatedSprite
	owned     string
	ownedArea image.Rectangle
	no, yes   *gui_helpers.Button
	price     shared.MoneyLabel // drawn on top of the yes button
	onConfirm func() error
}

func newConfirmState(
	boxFactory *gui_helpers.BoxFactory,
	buttonFactory *gui_helpers.ButtonFactory,
	moneyImage *ebiten.Image,
	offer campaign.ShopOffer,
	owned int,
	onConfirm func() error) *ConfirmState {

	// Centred on the screen.
	box := boxFactory.NewBox(image.Rect(
		(constants.ScreenWidth-dialogWidth)/2,
		(constants.ScreenHeight-dialogHeight)/2,
		(constants.ScreenWidth+dialogWidth)/2,
		(constants.ScreenHeight+dialogHeight)/2,
	))
	inner := box.Rect.Inset(dialogPadding)

	// Name at the top; buttons at the bottom, with "owned" above them.
	nameArea := image.Rect(inner.Min.X, inner.Min.Y, inner.Max.X, inner.Min.Y+nameHeight)
	buttonsY := inner.Max.Y - int(confirmButtonHeight)
	ownedBottom := buttonsY - ownedGap
	ownedArea := image.Rect(inner.Min.X, ownedBottom-ownedHeight, inner.Max.X, ownedBottom)

	// The monster goes in the middle of the space left.
	spriteX := float64(inner.Min.X+inner.Max.X) / 2
	spriteY := float64(nameArea.Max.Y+ownedArea.Min.Y) / 2
	images := ebiten_monster.LoadMonsterImagesByName(offer.Template.Name)
	sprite := ebiten_sprite.NewFromCentralPoint(spriteX, spriteY, images.Idle, 1, 0.1)
	sprite.SetDirectionRow(ebiten_sprite.FacingDown)

	no := buttonFactory.NewButton(float64(inner.Min.X), float64(buttonsY), "NO", confirmButtonWidth)
	yes := buttonFactory.NewButton(float64(inner.Max.X)-confirmButtonWidth, float64(buttonsY), "", confirmButtonWidth)

	return &ConfirmState{
		box:       box,
		name:      offer.Template.Name,
		nameArea:  nameArea,
		sprite:    sprite,
		owned:     fmt.Sprintf("owned: %d", owned),
		ownedArea: ownedArea,
		no:        no,
		yes:       yes,
		price:     shared.NewMoneyLabel(offer.Price, yes.Rect(), moneyImage, priceTextScale),
		onConfirm: onConfirm,
	}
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
	case c.yes.Contains(p):
		if err := c.onConfirm(); err != nil {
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
	gui_helpers.DrawTextCentered(screen, c.name, basicfont.Face7x13, nameTextScale, c.nameArea, color.White)
	c.sprite.Draw(screen)
	gui_helpers.DrawTextCentered(screen, c.owned, basicfont.Face7x13, ownedTextScale, c.ownedArea, color.White)

	c.yes.Draw(screen)
	c.no.Draw(screen)
	c.price.Draw(screen, color.White)
}
