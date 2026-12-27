package battle_state

import (
	"canon-tower-defense/debug"
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_background"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_deploy"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_monster"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_pool"
	"canon-tower-defense/ebiten/states/shared"
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/campaign"
	"canon-tower-defense/game/data"
	"canon-tower-defense/game/monster"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"golang.org/x/image/font/basicfont"
)

type BattleState struct {
	game               *battle.CanonTDGame
	sess               *campaign.Session
	ebitenBattleGround ebiten_background.EbitenBattleGround
	mc                 shared.MoneyCounter
	deployZone         ebiten_deploy.DeployZone
	backButton         *gui_helpers.Button
	playerPool         *ebiten_pool.EbitenPlayerPool
	playButton         ebiten_pool.PlayButton
	enemyTeam          *ebiten_monster.EbitenMonsterTeam
	playerTeam         *ebiten_monster.EbitenMonsterTeam
}

func NewBattleState(
	sesPointer *campaign.Session,
	level int, moneyImage *ebiten.Image,
	buildings *ebiten.Image,
	buttonFactory *gui_helpers.ButtonFactory) *BattleState {
	g := battle.Start(data.HardcodedLevelGenerator{}, level, &sesPointer.PlayerMonsters)

	layout := ebiten_monster.NewBoardLayout(g.Battleground)

	playButtonNormal := assets.DecodeImage(assets.AttackButton)
	playButtonPressed := assets.DecodeImage(assets.AttackPressed)

	swordIcon := assets.DecodeImage(assets.SwordIcon)

	return &BattleState{
		game:               &g,
		sess:               sesPointer,
		mc:                 shared.NewMoneyCounter(moneyImage),
		backButton:         buttonFactory.NewBackButton(20, constants.ScreenHeight-50),
		ebitenBattleGround: ebiten_background.NewEbitenBattleGround(g.Battleground, buildings),
		deployZone:         ebiten_deploy.NewDeployZone(g.Battleground, buildings),
		playerPool:         ebiten_pool.NewEbitenPlayerPool(g.PlayerPool),
		playButton:         ebiten_pool.NewPlayButton(playButtonNormal, playButtonPressed, swordIcon),
		enemyTeam:          ebiten_monster.NewEbitenMonsterTeam(&g.EnemyTeam, layout),
		playerTeam:         ebiten_monster.NewEbitenMonsterTeam(&g.PlayerTeam, layout),
	}
}

func (s *BattleState) Debug() string {
	return "battleState State"
}

// Update is the player's action: drag monsters from the pool onto the deploy squares
// (as many as the pool and the free squares allow), then press play to run the turn.
func (s *BattleState) Update(stack *states.StateStack, keys []ebiten.Key) error {
	s.enemyTeam.Update()
	s.playerTeam.Update()

	if st, started := ebiten_sprite.EbitenStrokeStarted(); started {
		if s.playButton.Contains(st.CurrentPosition()) {
			s.play(stack)
			return nil
		}

		if s.backButton.Contains(st.CurrentPosition()) {
			goBack(stack)
			return nil
		}
		s.playerPool.StrokeStart(st)
	}

	s.playerPool.Update()

	point, dragging := s.playerPool.Dragging()
	if dragging {
		s.deployZone.Highlight(point)
	} else {
		s.deployZone.ClearHighlight()
	}

	if template, point, dropped := s.playerPool.Dropped(); dropped {
		s.deploy(template, point)
		s.playerPool.ReleaseDrag()
		s.deployZone.ClearHighlight()
	}

	return nil
}

func goBack(stack *states.StateStack) {
	st := stack.StateFactory.Create(states.LevelSelectionStateName, stack)
	stack.Pop()
	stack.Switch(st)
}

func (s *BattleState) deploy(template monster.Template, p image.Point) {
	column, onSquare := s.deployZone.ColumnAt(p)
	if !onSquare {
		return
	}
	if err := s.game.PlayerDeployMonster(template, column); err != nil {
		debug.Printf("can't deploy %s on column %d: %v", template.Name, column, err)
		return
	}
	s.playerTeam.Sync()
}

func (s *BattleState) play(stack *states.StateStack) {
	s.playerPool.ReleaseDrag()
	s.deployZone.ClearHighlight()
	s.game.EndPlayerAction()
	s.playButton.SetAutomaticPhase()
	stack.Push(newTurnState(s.game, s.sess, s.playerTeam, s.enemyTeam, s.playButton.SetPlayingPhase))
}

func (s *BattleState) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, fmt.Sprintf("TPS: %0.2f\nbuild: %s", ebiten.ActualTPS(), constants.BuildStamp))
	s.ebitenBattleGround.Draw(screen)
	s.deployZone.Draw(screen)
	s.playButton.Draw(screen)
	s.playerTeam.Draw(screen)
	s.enemyTeam.Draw(screen)
	s.playerPool.Draw(screen)
	s.mc.Draw(screen, s.sess.CurrentMoney+s.game.MoneyEarned)
	s.backButton.Draw(screen)
	s.drawLevelNumber(screen)
}

func (s *BattleState) drawLevelNumber(screen *ebiten.Image) {
	const scale = 1.5
	label := fmt.Sprintf("LEVEL %d", s.game.GetLeveL())
	area := image.Rect(0, constants.ScreenHeight-40, constants.ScreenWidth, constants.ScreenHeight-10)
	gui_helpers.DrawTextCentered(screen, label, basicfont.Face7x13, scale, area, color.White)
}
