package battle_state

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_background"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_deploy"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_monster"
	"canon-tower-defense/game"
	"canon-tower-defense/game/data"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
	"image/color"
)

const GameOverLine float32 = 510

type BattleState struct {
	game               *game.CanonTDGame
	ebitenBattleGround ebiten_background.EbitenBattleGround
	deployZone         ebiten_deploy.DeployZone
	enemyTeam          *ebiten_monster.EbitenMonsterTeam
	playerTeam         *ebiten_monster.EbitenMonsterTeam
}

func NewBattleState(level int) *BattleState {
	g := game.Start(data.HardcodedLevelGenerator{}, level)

	layout := ebiten_monster.NewBoardLayout(g.Battleground)

	return &BattleState{
		game:               &g,
		ebitenBattleGround: ebiten_background.NewEbitenBattleGround(g.Battleground),
		deployZone:         ebiten_deploy.NewDeployZone(g.Battleground),
		enemyTeam:          ebiten_monster.NewEbitenMonsterTeam(&g.EnemyTeam, layout),
		playerTeam:         ebiten_monster.NewEbitenMonsterTeam(&g.PlayerTeam, layout),
	}
}

func (s *BattleState) Debug() string {
	return "battleState State"
}

// Update waits for the player's action. The player can't deploy monsters yet, so for now
// a click / tap / space just passes, and the turn plays out (move and attack, both teams).
// TODO replace with deploying a monster from the pool.
func (s *BattleState) Update(stack *states.StateStack, keys []ebiten.Key) error {
	s.enemyTeam.Update()
	s.playerTeam.Update()

	if playerPassed() {
		s.game.EndPlayerAction()
		stack.Push(newTurnState(s.game, s.playerTeam, s.enemyTeam))
	}

	return nil
}

func playerPassed() bool {
	touches := inpututil.AppendJustPressedTouchIDs(nil)
	return inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		len(touches) > 0
}

func (s *BattleState) Draw(screen *ebiten.Image) {
	s.ebitenBattleGround.Draw(screen)
	DrawGameOverLine(screen)
	s.deployZone.Draw(screen)
	s.playerTeam.Draw(screen)
	s.enemyTeam.Draw(screen)
	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %0.2f\nbuild: %s", ebiten.ActualTPS(), constants.BuildStamp))
	s.drawLevelNumber(screen)
}

func (s *BattleState) drawLevelNumber(screen *ebiten.Image) {
	const scale = 1.5
	label := fmt.Sprintf("LEVEL %d", s.game.GetLeveL())
	textWidth := float64(text.BoundString(basicfont.Face7x13, label).Dx()) * scale

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate((constants.ScreenWidth-textWidth)/2, constants.ScreenHeight-25)
	text.DrawWithOptions(screen, label, basicfont.Face7x13, op)
}

func DrawGameOverLine(screen *ebiten.Image) {
	lineColor := color.RGBA{R: 255, A: 255} // Red color

	vector.StrokeLine(screen, 0, GameOverLine,
		constants.ScreenWidth, GameOverLine,
		2, lineColor, false)
}
