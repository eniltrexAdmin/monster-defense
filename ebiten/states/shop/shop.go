package shop

import (
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/shared"
	"canon-tower-defense/game/session"

	"github.com/hajimehoshi/ebiten/v2"
)

type Shop struct {
	sesPointer *session.Session
	mc         shared.MoneyCounter
}

func NewShop(
	sesPointer *session.Session,
	moneyImage *ebiten.Image) Shop {
	state := Shop{
		sesPointer: sesPointer,
		mc:         shared.NewMoneyCounter(moneyImage),
	}

	return state
}

func (p Shop) Debug() string {
	return "Shop State"
}

func (p Shop) Update(stack *states.StateStack, keys []ebiten.Key) error {
	_, pressed := ebiten_sprite.EbitenStrokeStarted()
	if pressed {
		GoBack(stack)
	}
	return nil
}

func GoBack(stack *states.StateStack) {
	stack.Pop()
}

func (p Shop) Draw(screen *ebiten.Image) {
	p.mc.Draw(screen, p.sesPointer.CurrentMoney)
}
