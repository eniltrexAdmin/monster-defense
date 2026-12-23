package battle

import (
	"canon-tower-defense/debug"
	"canon-tower-defense/game/campaign"
	"canon-tower-defense/game/monster"
	"fmt"
)

type Turn int

// Phase is the step of the turn the game is in. A turn goes:
// player action -> player team moves -> player team attacks -> enemy team moves -> enemy team attacks.
type Phase uint8

const (
	PlayerActionPhase Phase = iota
	PlayerMovePhase
	PlayerAttackPhase
	EnemyMovePhase
	EnemyAttackPhase
)

type CanonTDGame struct {
	level        int
	Battleground *Battleground
	EnemyTeam    MonsterTeam
	PlayerPool   *campaign.PlayerPool
	PlayerTeam   MonsterTeam
	Turns        []UserActions
	turn         Turn
	phase        Phase
	MoneyEarned  campaign.Money
}

type LevelGenerator interface {
	Generate(level int) (*Battleground, MonsterTeam)
	DefaultMovement(t monster.Template, bg *Battleground) BattleGroundMovement
}

func Start(lg LevelGenerator, level int, pp *campaign.PlayerPool) CanonTDGame {
	bg, enemies := lg.Generate(level)

	return CanonTDGame{
		level:        level,
		Battleground: bg,
		EnemyTeam:    enemies,
		PlayerPool:   pp,
		PlayerTeam:   NewPlayerTeam(bg),
		phase:        PlayerActionPhase,
	}
}

type UserActions interface {
	OccurredOn() string
}

type DomainEvent struct {
	occurredOn string
}

func (e DomainEvent) OccurredOn() string {
	return e.occurredOn
}

func (g *CanonTDGame) CurrentTurn() Turn {
	return g.turn
}

func (g *CanonTDGame) CurrentPhase() Phase {
	return g.phase
}

func (g *CanonTDGame) checkPhase(expected Phase) {
	if g.phase != expected {
		panic(fmt.Sprintf("wrong phase: expected %d, game is in %d", expected, g.phase))
	}
}

// PlayerDeployMonster takes a monster from the pool and places it on the player's base row,
// in the given column. It fails, and the pool keeps the monster, if none is left
// or the square is taken. The player can deploy several monsters before EndPlayerAction.
// This is like a domain service, modifying two aggregate roots at once. atomically.
func (g *CanonTDGame) PlayerDeployMonster(template monster.Template, c BattleGroundColumn) error {
	g.checkPhase(PlayerActionPhase)
	if err := g.PlayerPool.CheckAvailable(template.Name); err != nil {
		return err
	}
	if err := g.PlayerTeam.Deploy(c, template, NewStraightMovement(1)); err != nil {
		return err
	}
	g.PlayerPool.Take(template.Name)
	return nil
}

// EndPlayerAction finishes the player's action: the turn plays out (the play button).
func (g *CanonTDGame) EndPlayerAction() {
	g.checkPhase(PlayerActionPhase)
	g.phase = PlayerMovePhase
}

func (g *CanonTDGame) PlayerTeamMoves() {
	g.checkPhase(PlayerMovePhase)
	g.PlayerTeam.charge()
	g.phase = PlayerAttackPhase
}

func (g *CanonTDGame) PlayerTeamAttacks() []MonsterAttacked {
	g.checkPhase(PlayerAttackPhase)
	attacks := g.PlayerTeam.attack(g.turn)
	g.collectRewards(attacks)
	g.phase = EnemyMovePhase
	return attacks
}

func (g *CanonTDGame) collectRewards(attacks []MonsterAttacked) {
	for _, a := range attacks {
		if a.Killed {
			g.MoneyEarned += a.Target.MoneyReward
		}
	}
}

func (g *CanonTDGame) EnemyTeamMoves() {
	g.checkPhase(EnemyMovePhase)
	g.EnemyTeam.charge()
	g.phase = EnemyAttackPhase
}

// EnemyTeamAttacks is the last step of the turn: afterward it's the player's turn again.
func (g *CanonTDGame) EnemyTeamAttacks() []MonsterAttacked {
	g.checkPhase(EnemyAttackPhase)
	attacks := g.EnemyTeam.attack(g.turn)
	g.turn++
	g.phase = PlayerActionPhase
	g.printBattleGround()
	return attacks
}

// EnemiesDefeated the player wins when no enemy is alive.
func (g *CanonTDGame) EnemiesDefeated() bool {
	return !g.EnemyTeam.AnyAlive()
}

// EnemyReachedBase the player loses when a living enemy walks past row 0.
func (g *CanonTDGame) EnemyReachedBase() bool {
	for _, m := range g.EnemyTeam.Monsters {
		if m.IsAlive() && m.CurrentRow < 0 {
			return true
		}
	}
	return false
}

func (g *CanonTDGame) printBattleGround() {
	for _, monster := range g.EnemyTeam.Monsters {
		debug.Printf("enemy %s at row %d column %d, life %d/%d", monster.Name, monster.CurrentRow, monster.CurrentColumn, monster.HealthPoints, monster.MaxLife)
	}
	for _, monster := range g.PlayerTeam.Monsters {
		debug.Printf("player %s at row %d column %d, life %d/%d", monster.Name, monster.CurrentRow, monster.CurrentColumn, monster.HealthPoints, monster.MaxLife)
	}
}

func (g *CanonTDGame) GetLeveL() int {
	return g.level
}

type BattleStarted struct {
	DomainEvent
}
