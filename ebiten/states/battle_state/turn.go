package battle_state

import (
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_monster"
	"canon-tower-defense/ebiten/states/game_over_state"
	"canon-tower-defense/ebiten/states/victory_state"
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/campaign"

	"github.com/hajimehoshi/ebiten/v2"
)

// TurnState plays the turn after the player's action, one phase at a time:
// player team moves, player team attacks, enemy team moves, enemy team attacks.
// Each phase changes the domain and starts the animations; the next one waits until they finish.
type TurnState struct {
	game       *battle.CanonTDGame
	sesPointer *campaign.Session
	playerTeam *ebiten_monster.EbitenMonsterTeam
	enemyTeam  *ebiten_monster.EbitenMonsterTeam
	phases     []func()
	next       int
	onFinished func()
}

func newTurnState(
	g *battle.CanonTDGame,
	ses *campaign.Session,
	playerTeam,
	enemyTeam *ebiten_monster.EbitenMonsterTeam,
	onFinished func(),
	) *TurnState {
	s := &TurnState{
		game:       g,
		sesPointer: ses,
		playerTeam: playerTeam,
		enemyTeam:  enemyTeam,
		onFinished: onFinished,
	}
	s.phases = []func(){
		func() {
			g.PlayerTeamMoves()
			playerTeam.MoveToBoardPositions()
		},
		func() {
			playAttacks(g.PlayerTeamAttacks(), playerTeam, enemyTeam)
		},
		func() {
			g.EnemyTeamMoves()
			enemyTeam.MoveToBoardPositions()
		},
		func() {
			playAttacks(g.EnemyTeamAttacks(), enemyTeam, playerTeam)
		},
	}
	return s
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
	s.playerTeam.Update()
	s.enemyTeam.Update()

	if s.playerTeam.IsBusy() || s.enemyTeam.IsBusy() {
		return nil
	}

	// TODO that should follow the factory actually.
	if s.game.EnemiesDefeated() {
		stack.Switch(victory_state.NewVictoryState(s.sesPointer, s.enemyTeam, s.game.GetLeveL(), s.game.MoneyEarned))
		return nil
	}
	if s.game.EnemyReachedBase() {
		stack.Switch(game_over_state.NewGameOverState(s.enemyTeam))
		return nil
	}

	if s.next == len(s.phases) {
		s.onFinished()
		stack.Pop()
		return nil
	}
	s.phases[s.next]()
	s.next++
	return nil
}

func (s *TurnState) Draw(screen *ebiten.Image) {}
