package shared

import (
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/game/campaign"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

const (
	coinSize = 16.0
	coinGap  = 4.0 // space between the coin and the number
)

type IconLabel struct {
	icon      ebiten_sprite.EbitenSprite
	text      string
	textArea  image.Rectangle
	textScale float64
}

func NewMoneyLabel(price campaign.Money, area image.Rectangle, moneyImage *ebiten.Image, textScale float64) IconLabel {
	return NewIconLabel(fmt.Sprintf("%d", price), area, moneyImage, coinSize, textScale)
}

func NewIconLabel(text string, area image.Rectangle, icon *ebiten.Image, iconSize, textScale float64) IconLabel {
	textWidth, _ := gui_helpers.TextSize(basicfont.Face7x13, text)
	textWidth *= textScale

	left := float64(area.Min.X) + (float64(area.Dx())-iconSize-coinGap-textWidth)/2
	iconY := float64(area.Min.Y) + (float64(area.Dy())-iconSize)/2
	textLeft := int(left + iconSize + coinGap)

	return IconLabel{
		icon:      ebiten_sprite.NewFromTopLeftCornerScaleImage(left, iconY, icon, iconSize),
		text:      text,
		textArea:  image.Rect(textLeft, area.Min.Y, textLeft+int(textWidth), area.Max.Y),
		textScale: textScale,
	}
}

func (l *IconLabel) Draw(screen *ebiten.Image, textColor color.Color) {
	l.icon.Draw(screen)
	gui_helpers.DrawTextCentered(screen, l.text, basicfont.Face7x13, l.textScale, l.textArea, textColor)
}
