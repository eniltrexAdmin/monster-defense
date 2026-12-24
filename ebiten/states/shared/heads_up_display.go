package shared

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/game/campaign"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

const (
	moneyIconSize  = 32 // money.png is 32x32
	moneyTextWidth = 60
	moneyMargin    = 5
	moneyTextScale = 1.5
)

type MoneyCounter struct {
	icon *ebiten.Image
}

func NewMoneyCounter(icon *ebiten.Image) MoneyCounter {
	return MoneyCounter{icon: icon}
}

func (mc MoneyCounter) Draw(screen *ebiten.Image, amount campaign.Money) {
	textRight := constants.ScreenWidth - moneyMargin
	textLeft := textRight - moneyTextWidth
	top := constants.ScreenHeight - moneyMargin*2 - moneyIconSize

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(textLeft-moneyIconSize+10), float64(top))
	screen.DrawImage(mc.icon, op)

	area := image.Rect(textLeft, top+3, textRight, top+moneyIconSize)
	gui_helpers.DrawTextCentered(screen,
		fmt.Sprintf("%d", amount),
		basicfont.Face7x13,
		moneyTextScale, area, color.White)
}
