package confirm_state

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

const (
	dialogWidth   = 320
	dialogHeight  = 170
	dialogPadding = 20 // space inside the frame

	confirmButtonWidth  = 105.0
	confirmButtonHeight = confirmButtonWidth / gui_helpers.ButtonAspectRatio // 35

	textScale = 1.5
)

var overlayColor = color.RGBA{A: 160} // darkens the state below

// ConfirmState is a modal: pushed on top of another state, it asks a question with YES and NO.
// YES runs onConfirm: if it fails, the error is shown with an OK button instead.
// Closing pops it, back to the state below (which is still drawn underneath).
type ConfirmState struct {
	box       gui_helpers.Box
	question  string
	onConfirm func() error
	yes, no   *gui_helpers.Button
}

func NewConfirmState(
	boxFactory *gui_helpers.BoxFactory,
	buttonFactory *gui_helpers.ButtonFactory,
	question string, onConfirm func() error) *ConfirmState {

	// Centred on the screen.
	box := boxFactory.NewBox(image.Rect(
		(constants.ScreenWidth-dialogWidth)/2,
		(constants.ScreenHeight-dialogHeight)/2,
		(constants.ScreenWidth+dialogWidth)/2,
		(constants.ScreenHeight+dialogHeight)/2,
	))

	buttonsY := float64(box.Rect.Max.Y-dialogPadding) - confirmButtonHeight
	noX := float64(box.Rect.Min.X + dialogPadding)
	yesX := float64(box.Rect.Max.X-dialogPadding) - confirmButtonWidth

	return &ConfirmState{
		box:       box,
		question:  question,
		onConfirm: onConfirm,
		no:        buttonFactory.NewButton(noX, buttonsY, "NO", confirmButtonWidth),
		yes:       buttonFactory.NewButton(yesX, buttonsY, "YES", confirmButtonWidth),
	}
}

func (c *ConfirmState) Debug() string {
	return "Confirm State"
}

func (c *ConfirmState) Update(stack *states.StateStack, keys []ebiten.Key) error {
	stroke, pressed := ebiten_sprite.EbitenStrokeStarted()
	if !pressed {
		return nil
	}
	p := image.Pt(stroke.CurrentPosition())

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

	buttonsTop := c.box.Rect.Max.Y - dialogPadding - int(confirmButtonHeight)
	questionArea := image.Rect(c.box.Rect.Min.X, c.box.Rect.Min.Y, c.box.Rect.Max.X, buttonsTop)
	gui_helpers.DrawTextCentered(screen, c.question, basicfont.Face7x13, textScale, questionArea, color.White)

	c.yes.Draw(screen)
	c.no.Draw(screen)
}
