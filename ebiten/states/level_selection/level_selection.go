package level_selection

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/shared"
	"canon-tower-defense/game/campaign"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

type LevelSelection struct {
	sesPointer *campaign.Session
	levels     []*Level
	shop       ebiten_sprite.EbitenSprite
	mc         shared.MoneyCounter
}

func NewLevelSelection(
	sesPointer *campaign.Session,
	buildings *ebiten.Image,
	moneyImage *ebiten.Image,
	bf *gui_helpers.ButtonFactory) LevelSelection {
	state := LevelSelection{
		sesPointer: sesPointer,
		levels:     NewLevelSet(sesPointer.CompletedLevels, bf),
		shop:       newShopSprite(buildings),
		mc:         shared.NewMoneyCounter(moneyImage),
	}

	return state
}

func (p LevelSelection) Debug() string {
	return "LevelSelection State"
}

func (p LevelSelection) Update(stack *states.StateStack, keys []ebiten.Key) error {
	x, y := ebiten.CursorPosition()
	for _, level := range p.levels {
		level.Update(x, y)
	}

	stroke, pressed := ebiten_sprite.EbitenStrokeStarted()
	if !pressed {
		return nil
	}
	x, y = stroke.CurrentPosition()

	if selectedLevel := p.GetSelectedLevel(x, y); selectedLevel != nil {
		ebiten_sound.Play(ebiten_sound.SelectLevel)
		GoBattle(stack, selectedLevel.LevelNumber)
		return nil
	}
	if p.shopSelected(x, y) {
		GoShop(stack)
	}
	return nil
}

func (p LevelSelection) GetSelectedLevel(xInt, yInt int) *Level {
	for _, level := range p.levels {
		if level.enabled && level.InBounds(xInt, yInt) {
			return level
		}
	}
	return nil
}

func (p LevelSelection) shopSelected(xInt, yInt int) bool {
	return p.shop.InBounds(xInt, yInt)
}

func GoBattle(stack *states.StateStack, level int) {
	bs := stack.StateFactory.Create(states.BattleStateName, level)
	stack.Switch(bs)
}

func GoShop(stack *states.StateStack) {
	bs := stack.StateFactory.Create(states.ShopStateName)
	stack.Push(bs)
}

func (p LevelSelection) Draw(screen *ebiten.Image) {
	for _, level := range p.levels {
		level.Draw(screen)
	}
	p.shop.Draw(screen)
	p.mc.Draw(screen, p.sesPointer.CurrentMoney)
}

func newShopSprite(buildings *ebiten.Image) ebiten_sprite.EbitenSprite {
	const shopWidth = 50.0
	const shopMargin = 15.0
	shopRect := image.Rect(64, 1784, 96, 1824)
	shopImage := buildings.SubImage(shopRect).(*ebiten.Image)

	// The sprite is 32x40, so at 50 wide it is 62.5 tall.
	shopHeight := shopWidth * float64(shopRect.Dy()) / float64(shopRect.Dx())
	x := 45.0
	y := float64(constants.ScreenHeight) - shopMargin - shopHeight
	return ebiten_sprite.NewFromTopLeftCornerScaleImage(x, y, shopImage, shopWidth)
}
