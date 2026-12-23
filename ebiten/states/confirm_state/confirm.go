package confirm_state

import (
	"canon-tower-defense/ebiten/assets"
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
	buttonMargin   = 10
	textPadding    = 20 // space between the text and the sides of the dialog
	screenMargin   = 10 // the dialog never gets closer than this to the screen sides
	textScale      = 1.5
	questionHeight = 100
)

var overlayColor = color.RGBA{A: 160} // darkens the state below

// ConfirmState is a modal: pushed on top of another state, it asks a question with YES and NO.
// YES runs onConfirm: if it fails, the error is shown with an OK button instead.
// Closing pops it, back to the state below (which is still drawn underneath).
type ConfirmState struct {
	box       gui_helpers.Box
	buttons   assets.ButtonImages
	question  string
	onConfirm func() error

	errorMessage string // set when onConfirm failed

	dialog      image.Rectangle
	yes, no, ok *gui_helpers.Button
}

func NewConfirmState(box gui_helpers.Box, buttons assets.ButtonImages, question string, onConfirm func() error) *ConfirmState {
	c := &ConfirmState{
		box:       box,
		buttons:   buttons,
		question:  question,
		onConfirm: onConfirm,
	}
	c.layout(question)
	return c
}

// layout sizes the dialog to fit the message on one line and places it and its buttons centred.
func (c *ConfirmState) layout(message string) {
	buttonWidth, buttonHeight := gui_helpers.ButtonSize(c.buttons)
	minDialogWidth := 2*buttonWidth + 3*buttonMargin // room for YES and NO side by side
	dialogHeight := questionHeight + buttonHeight + buttonMargin

	textWidth, _ := gui_helpers.TextSize(basicfont.Face7x13, message)
	width := max(minDialogWidth, int(textWidth*textScale)+2*textPadding)
	width = min(width, constants.ScreenWidth-2*screenMargin)

	left := (constants.ScreenWidth - width) / 2
	top := (constants.ScreenHeight - dialogHeight) / 2
	c.dialog = image.Rect(left, top, left+width, top+dialogHeight)

	buttonsTop := c.dialog.Max.Y - buttonMargin - buttonHeight
	centerX := left + width/2
	c.yes = gui_helpers.NewButton(c.buttons, left+buttonMargin, buttonsTop, "YES")
	c.no = gui_helpers.NewButton(c.buttons, c.dialog.Max.X-buttonMargin-buttonWidth, buttonsTop, "NO")
	c.ok = gui_helpers.NewButton(c.buttons, centerX-buttonWidth/2, buttonsTop, "OK")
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

	if c.errorMessage != "" {
		if c.ok.Contains(p) {
			stack.Pop()
		}
		return nil
	}

	switch {
	case c.yes.Contains(p):
		if err := c.onConfirm(); err != nil {
			c.errorMessage = err.Error()
			c.layout(c.errorMessage)
			return nil
		}
		stack.Pop()
	case c.no.Contains(p):
		stack.Pop()
	}
	return nil
}

func (c *ConfirmState) Draw(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, constants.ScreenWidth, constants.ScreenHeight, overlayColor, false)

	c.box.Draw(screen, c.dialog)
	message := c.question
	if c.errorMessage != "" {
		message = c.errorMessage
	}
	questionArea := image.Rect(c.dialog.Min.X, c.dialog.Min.Y, c.dialog.Max.X, c.dialog.Min.Y+questionHeight)
	gui_helpers.DrawTextCentered(screen, message, basicfont.Face7x13, textScale, questionArea, color.White)

	if c.errorMessage != "" {
		c.ok.Draw(screen)
		return
	}
	c.yes.Draw(screen)
	c.no.Draw(screen)
}
