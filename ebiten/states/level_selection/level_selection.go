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
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

const (
	titleScale     = 2
	titleBarHeight = 50
	backMargin     = 10
	ticksPerFrame  = 9
)

var (
	titleBar  = image.Rect(0, 0, constants.ScreenWidth, titleBarHeight)
	bottomBar = image.Rect(0, constants.ScreenHeight-90, constants.ScreenWidth, constants.ScreenHeight)
	barColor  = color.RGBA{A: 170} // makes the white text readable over the snow
)

type LevelSelection struct {
	sesPointer *campaign.Session
	title      string
	background *ebiten_sprite.EbitenAnimatedSprite
	levels     []*Level
	shop       ebiten_sprite.EbitenSprite
	mc         shared.MoneyCounter
	back       *gui_helpers.Button
}

func NewLevelSelection(
	sesPointer *campaign.Session,
	world campaign.World,
	background *ebiten.Image,
	buildings *ebiten.Image,
	moneyImage *ebiten.Image,
	bf *gui_helpers.ButtonFactory) LevelSelection {
	state := LevelSelection{
		sesPointer: sesPointer,
		title:      world.Name(),
		background: newBackground(background),
		levels:     NewLevelSet(sesPointer, world, bf),
		shop:       newShopSprite(buildings),
		mc:         shared.NewMoneyCounter(moneyImage),
		back:       bf.NewBackButton(backMargin, (titleBarHeight-gui_helpers.BackButtonHeight)/2),
	}

	return state
}

func newBackground(img *ebiten.Image) *ebiten_sprite.EbitenAnimatedSprite {
	sheet := ebiten_sprite.NewAnimatedSpriteSheet(img, constants.ScreenWidth, constants.ScreenHeight)
	sprite := ebiten_sprite.NewFromCentralPoint(
		constants.ScreenWidth/2, constants.ScreenHeight/2, sheet, 1, 1.0/ticksPerFrame)
	return &sprite
}

func (p LevelSelection) Debug() string {
	return "LevelSelection State"
}

func (p LevelSelection) Update(stack *states.StateStack, keys []ebiten.Key) error {
	p.background.Update()
	cp := ebiten_sprite.CursorPoint()
	for _, level := range p.levels {
		level.Update(cp)
	}

	stroke, pressed := ebiten_sprite.EbitenStrokeStarted()
	if !pressed {
		return nil
	}
	point := stroke.CurrentPosition()

	if selectedLevel := p.GetSelectedLevel(point); selectedLevel != nil {
		ebiten_sound.Play(ebiten_sound.SelectLevel)
		GoBattle(stack, selectedLevel.level)
		return nil
	}
	if p.back.IsClicked(point) {
		stack.Switch(stack.StateFactory.WorldSelectionState())
		return nil
	}
	if p.shopSelected(point) {
		GoShop(stack)
	}
	return nil
}

func (p LevelSelection) GetSelectedLevel(point image.Point) *Level {
	for _, level := range p.levels {
		if level.IsSelectedBy(point) {
			return level
		}
	}
	return nil
}

func (p LevelSelection) shopSelected(po image.Point) bool {
	return p.shop.InBounds(po)
}

func GoBattle(stack *states.StateStack, level campaign.Level) {
	stack.Switch(stack.StateFactory.BattleState(level))
}

func GoShop(stack *states.StateStack) {
	stack.Push(stack.StateFactory.ShopState())
}

func (p LevelSelection) Draw(screen *ebiten.Image) {
	p.background.Draw(screen)
	drawBar(screen, titleBar)
	drawBar(screen, bottomBar)
	gui_helpers.DrawTextCentered(screen, p.title, basicfont.Face7x13, titleScale, titleBar, color.White)
	for _, level := range p.levels {
		level.Draw(screen)
	}
	p.back.Draw(screen)
	p.shop.Draw(screen)
	p.mc.Draw(screen, p.sesPointer.CurrentMoney)
}

func drawBar(screen *ebiten.Image, area image.Rectangle) {
	vector.DrawFilledRect(screen,
		float32(area.Min.X), float32(area.Min.Y), float32(area.Dx()), float32(area.Dy()), barColor, false)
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
