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

type MoneyLabel struct {
	coin      ebiten_sprite.EbitenSprite
	text      string
	textArea  image.Rectangle
	textScale float64
}

func NewMoneyLabel(price campaign.Money, area image.Rectangle, moneyImage *ebiten.Image, textScale float64) MoneyLabel {
	text := fmt.Sprintf("%d", price)
	textWidth, _ := gui_helpers.TextSize(basicfont.Face7x13, text)
	textWidth *= textScale

	left := float64(area.Min.X) + (float64(area.Dx())-coinSize-coinGap-textWidth)/2
	coinY := float64(area.Min.Y) + (float64(area.Dy())-coinSize)/2
	textLeft := int(left + coinSize + coinGap)

	return MoneyLabel{
		coin:      ebiten_sprite.NewFromTopLeftCornerScaleImage(left, coinY, moneyImage, coinSize),
		text:      text,
		textArea:  image.Rect(textLeft, area.Min.Y, textLeft+int(textWidth), area.Max.Y),
		textScale: textScale,
	}
}

func (l *MoneyLabel) Draw(screen *ebiten.Image, textColor color.Color) {
	l.coin.Draw(screen)
	gui_helpers.DrawTextCentered(screen, l.text, basicfont.Face7x13, l.textScale, l.textArea, textColor)
}
