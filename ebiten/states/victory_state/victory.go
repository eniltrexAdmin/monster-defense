package victory_state

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_monster"
	"canon-tower-defense/ebiten/states/shared"
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/campaign"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

const (
	boxWidth      = 360
	boxBaseHeight = 350
	boxPadding    = 25

	// distances from the top of the inside of the box
	survivorsTitleTop = 55
	survivorsCenter   = 120
	survivorsCountTop = 150
	moneyTop          = 190

	titleHeight    = 40
	lineHeight     = 24
	moneyRowHeight = 30
	totalGap       = 6 // around the line above the total
	amountWidth    = 90
	survivorWidth  = 60

	titleScale    = 3
	textScale     = 1.5
	continueScale = 1
)

type survivorGroup struct {
	sprite    ebiten_sprite.EbitenAnimatedSprite
	count     int
	countArea image.Rectangle
}

type moneyRow struct {
	label  string
	area   image.Rectangle
	amount shared.IconLabel
}

type gain struct {
	label  string
	amount campaign.Money
}

func gainsOf(report battle.VictoryReport) []gain {
	var gains []gain
	for _, k := range report.Kills {
		gains = append(gains, gain{fmt.Sprintf("%s: %d x %d", k.Name, k.Count, k.Reward), k.Total()})
	}
	if report.FirstWinBonus > 0 {
		gains = append(gains, gain{"First win bonus", report.FirstWinBonus})
	}
	return gains
}

type VictoryState struct {
	enemyTeam *ebiten_monster.EbitenMonsterTeam // to finish the dying animations
	world     campaign.World
	box       gui_helpers.Box
	inner     image.Rectangle
	survivors []*survivorGroup
	moneyRows []moneyRow
	totalLine image.Rectangle
}

func NewVictoryState(
	boxFactory *gui_helpers.BoxFactory,
	moneyImage *ebiten.Image,
	enemyTeam *ebiten_monster.EbitenMonsterTeam,
	report battle.VictoryReport,
	world campaign.World,
) *VictoryState {
	ebiten_sound.Play(ebiten_sound.Victory)
	gains := gainsOf(report)
	boxHeight := boxBaseHeight + len(gains)*moneyRowHeight
	box := boxFactory.NewBox(image.Rect(
		(constants.ScreenWidth-boxWidth)/2,
		(constants.ScreenHeight-boxHeight)/2,
		(constants.ScreenWidth+boxWidth)/2,
		(constants.ScreenHeight+boxHeight)/2,
	))
	inner := box.Rect.Inset(boxPadding)

	var rows []moneyRow
	top := inner.Min.Y + moneyTop
	// addRow adds a line below the previous one.
	addRow := func(label string, amount campaign.Money) {
		area := image.Rect(inner.Min.X, top, inner.Max.X, top+moneyRowHeight)
		amountArea := area
		amountArea.Min.X = area.Max.X - amountWidth
		rows = append(rows, moneyRow{
			label:  label,
			area:   area,
			amount: shared.NewMoneyLabel(amount, amountArea, moneyImage, textScale),
		})
		top += moneyRowHeight
	}

	addRow("current money", report.StartingMoney)
	for _, g := range gains {
		addRow(g.label, g.amount)
	}

	top += totalGap
	totalLine := image.Rect(inner.Min.X, top, inner.Max.X, top+2)
	top += totalGap
	addRow("total", report.TotalMoney)

	return &VictoryState{
		enemyTeam: enemyTeam,
		world:     world,
		box:       box,
		inner:     inner,
		survivors: newSurvivorGroups(report.Survivors, inner),
		moneyRows: rows,
		totalLine: totalLine,
	}
}

// newSurvivorGroups counts the monsters by name and places the groups in a centred row.
func newSurvivorGroups(names []string, inner image.Rectangle) []*survivorGroup {
	counts := make(map[string]int)
	var types []string // a map has no order: keep the one they were deployed in
	for _, name := range names {
		if counts[name] == 0 {
			types = append(types, name)
		}
		counts[name]++
	}

	left := (inner.Min.X+inner.Max.X)/2 - len(types)*survivorWidth/2
	countTop := inner.Min.Y + survivorsCountTop

	groups := make([]*survivorGroup, 0, len(types))
	for i, name := range types {
		x := left + i*survivorWidth
		images := ebiten_monster.LoadMonsterImagesByName(name)
		sprite := ebiten_sprite.NewFromCentralPoint(
			float64(x+survivorWidth/2), float64(inner.Min.Y+survivorsCenter), images.Idle, 1, 0.1)
		sprite.SetDirectionRow(ebiten_sprite.FacingDown)
		groups = append(groups, &survivorGroup{
			sprite:    sprite,
			count:     counts[name],
			countArea: image.Rect(x, countTop, x+survivorWidth, countTop+lineHeight),
		})
	}
	return groups
}

func (s *VictoryState) Debug() string {
	return "VictoryState State"
}

func (s *VictoryState) Update(stack *states.StateStack, keys []ebiten.Key) error {
	s.enemyTeam.Update()
	for _, group := range s.survivors {
		group.sprite.Update()
	}

	if _, pressed := ebiten_sprite.EbitenStrokeStarted(); pressed {
		st := stack.StateFactory.LevelSelectionState(s.world)
		stack.Pop()
		stack.Pop()
		stack.Switch(st)
	}
	return nil
}

func (s *VictoryState) Draw(screen *ebiten.Image) {
	s.box.Draw(screen)
	s.drawCentered(screen, "VICTORY!", 0, titleHeight, titleScale)

	title := "survivors"
	if len(s.survivors) == 0 {
		title = "no survivors"
	}
	s.drawCentered(screen, title, survivorsTitleTop, lineHeight, textScale)
	for _, group := range s.survivors {
		group.sprite.Draw(screen)
		gui_helpers.DrawTextCentered(screen, fmt.Sprintf("x%d", group.count), basicfont.Face7x13, textScale, group.countArea, color.White)
	}
	for i := range s.moneyRows {
		row := &s.moneyRows[i]
		gui_helpers.DrawTextLeft(screen, row.label, basicfont.Face7x13, textScale, row.area, color.White)
		row.amount.Draw(screen, color.White)
	}
	vector.DrawFilledRect(screen,
		float32(s.totalLine.Min.X), float32(s.totalLine.Min.Y),
		float32(s.totalLine.Dx()), float32(s.totalLine.Dy()), color.White, false)

	s.drawCentered(screen, "tap to continue", s.inner.Dy()-lineHeight, lineHeight, continueScale)

	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %0.2f", ebiten.ActualTPS()))
}

func (s *VictoryState) drawCentered(screen *ebiten.Image, text string, top, height int, scale float64) {
	area := image.Rect(s.inner.Min.X, s.inner.Min.Y+top, s.inner.Max.X, s.inner.Min.Y+top+height)
	gui_helpers.DrawTextCentered(screen, text, basicfont.Face7x13, scale, area, color.White)
}
