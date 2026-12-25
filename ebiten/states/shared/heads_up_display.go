package shared

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/game/campaign"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	counterWidth     = 90
	counterHeight    = 32
	counterMargin    = 5
	counterTextScale = 1.5
)

var counterArea = image.Rect(
	constants.ScreenWidth-counterMargin-counterWidth,
	constants.ScreenHeight-counterMargin-counterHeight,
	constants.ScreenWidth-counterMargin,
	constants.ScreenHeight-counterMargin,
)

type MoneyCounter struct {
	icon *ebiten.Image
}

func NewMoneyCounter(icon *ebiten.Image) MoneyCounter {
	return MoneyCounter{icon: icon}
}

func (mc MoneyCounter) Draw(screen *ebiten.Image, amount campaign.Money) {
	label := NewMoneyLabel(amount, counterArea, mc.icon, counterTextScale)
	label.Draw(screen, color.White)
}
