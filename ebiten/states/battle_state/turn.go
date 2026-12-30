package battle_state

import (
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_monster"
	"canon-tower-defense/ebiten/states/game_over_state"
	"canon-tower-defense/ebiten/states/victory_state"
	"canon-tower-defense/game/battle"

	"github.com/hajimehoshi/ebiten/v2"
)

// TurnState plays the turn after the player's action, one phase at a time:
// player team moves, player team attacks, enemy team moves, enemy team attacks.
// Each phase changes the domain and starts the animations; the next one waits until they finish.
type TurnState struct {
	battle *BattleState
	phases []func()
	next   int
}

func newTurnState(b *BattleState) *TurnState {
	return &TurnState{
		battle: b,
		phases: []func(){
			func() {
				b.game.PlayerTeamMoves()
				b.playerTeam.MoveToBoardPositions()
			},
			func() {
				playAttacks(b.game.PlayerTeamAttacks(), b.playerTeam, b.enemyTeam)
			},
			func() {
				b.game.EnemyTeamMoves()
				b.enemyTeam.MoveToBoardPositions()
			},
			func() {
				playAttacks(b.game.EnemyTeamAttacks(), b.enemyTeam, b.playerTeam)
			},
		},
	}
}

// playAttacks: attackers play the attack animation and their targets the hit one, at the same time.
func playAttacks(attacks []battle.MonsterAttacked, attackers, targets *ebiten_monster.EbitenMonsterTeam) {
	for _, a := range attacks {
		if attacker := attackers.Find(a.Attacker); attacker != nil {
			attacker.Attack()
		}
		if target := targets.Find(a.Target); target != nil {
			target.Hit(a.Damage, a.Killed)
		}
	}
}

func (s *TurnState) Debug() string {
	return "Turn State"
}

func (s *TurnState) Update(stack *states.StateStack, keys []ebiten.Key) error {
	b := s.battle
	b.playerTeam.Update()
	b.enemyTeam.Update()

	if b.playerTeam.IsBusy() || b.enemyTeam.IsBusy() {
		return nil
	}

	if b.game.EnemiesDefeated() {
		s.win(stack)
		return nil
	}
	if b.game.EnemyReachedBase() {
		b.sess.FinishBattle(b.game.RemainingPool())
		stack.Switch(game_over_state.NewGameOverState(b.enemyTeam))
		return nil
	}

	if s.next == len(s.phases) {
		b.playButton.SetPressed(false)
		stack.Pop()
		return nil
	}
	s.phases[s.next]()
	s.next++
	return nil
}

func (s *TurnState) win(stack *states.StateStack) {
	b := s.battle
	b.sess.FinishBattle(b.game.RemainingPool())
	b.firstWinBonus = b.sess.CompleteLevel(b.game.GetLeveL(), b.game.MoneyEarned)
	stack.Switch(victory_state.NewVictoryState(
		b.boxFactory,
		b.moneyImage,
		b.enemyTeam,
		b.game,
		b.startingMoney,
		b.firstWinBonus))
}

func (s *TurnState) Draw(screen *ebiten.Image) {}
