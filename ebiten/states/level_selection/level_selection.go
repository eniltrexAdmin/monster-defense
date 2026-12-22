package level_selection

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/shared"
	"canon-tower-defense/game/session"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type LevelSelection struct {
	sesPointer *session.Session
	levels     []*Level
	touchIDs   []ebiten.TouchID
	shop       ebiten_sprite.EbitenSprite
	mc         shared.MoneyCounter
}

func NewLevelSelection(
	sesPointer *session.Session,
	buildings *ebiten.Image,
	moneyImage *ebiten.Image,
	buttonImages assets.ButtonImages) LevelSelection {
	state := LevelSelection{
		sesPointer: sesPointer,
		levels:     NewLevelSet(sesPointer.CompletedLevels, buttonImages),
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

	var selectedLevel *Level

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		selectedLevel = p.GetSelectedLevel(x, y)
	}
	p.touchIDs = inpututil.AppendJustPressedTouchIDs(p.touchIDs[:0])
	for _, id := range p.touchIDs {
		x, y = ebiten.TouchPosition(id)
		selectedLevel = p.GetSelectedLevel(ebiten.TouchPosition(id))
	}
	if selectedLevel != nil {
		ebiten_sound.Play(ebiten_sound.SelectLevel)
		GoBattle(stack, selectedLevel.LevelNumber)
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

func GoBattle(stack *states.StateStack, level int) {
	bs := stack.StateFactory.Create(states.BattleStateName, level)
	stack.Switch(bs)
}

func (p LevelSelection) Draw(screen *ebiten.Image) {
	for _, level := range p.levels {
		level.Draw(screen)
	}
	p.shop.Draw(screen)
	p.mc.Draw(screen, p.sesPointer.CurrentMoney)
}

func newShopSprite(buildings *ebiten.Image) ebiten_sprite.EbitenSprite {
	var shopScale = 1.5
	var shopMargin float64 = 25

	var shopRect = image.Rect(64, 1784, 96, 1824)

	shopImage := buildings.SubImage(shopRect).(*ebiten.Image)

	width := float64(shopRect.Dx()) * shopScale
	height := float64(shopRect.Dy()) * shopScale
	x := shopMargin
	y := float64(constants.ScreenHeight) - height - shopMargin

	return ebiten_sprite.NewEbitenSprite(x, y, width, height, shopImage, shopScale)
}
