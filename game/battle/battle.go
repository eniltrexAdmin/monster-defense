package battle

import (
	"canon-tower-defense/debug"
	"canon-tower-defense/game/campaign"
	"canon-tower-defense/game/monster"
	"fmt"
	"slices"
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

type MonsterTDGame struct {
	level        int
	Battleground *Battleground
	EnemyTeam    MonsterTeam
	PlayerPool   *campaign.PlayerPool
	PlayerTeam   MonsterTeam
	Turns        []UserActions
	turn         Turn
	phase        Phase
	deployed     []*Monster
	played       []*Monster
	MoneyEarned  campaign.Money
}

type LevelGenerator interface {
	Generate(level int) (*Battleground, MonsterTeam)
}

func Start(lg LevelGenerator, level int, pp *campaign.PlayerPool) MonsterTDGame {
	bg, enemies := lg.Generate(level)

	return MonsterTDGame{
		level:        level,
		Battleground: bg,
		EnemyTeam:    enemies,
		PlayerPool:   pp.Clone(),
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

func (g *MonsterTDGame) CanCancel() bool {
	return len(g.deployed) > 0
}

func (g *MonsterTDGame) CurrentTurn() Turn {
	return g.turn
}

func (g *MonsterTDGame) CurrentPhase() Phase {
	return g.phase
}

func (g *MonsterTDGame) checkPhase(expected Phase) {
	if g.phase != expected {
		panic(fmt.Sprintf("wrong phase: expected %d, game is in %d", expected, g.phase))
	}
}

// PlayerDeployMonster takes a monster from the pool and places it on the player's base row,
// in the given column. It fails, and the pool keeps the monster, if none is left
// or the square is taken. The player can deploy several monsters before EndPlayerAction.
// This is like a domain service, modifying two aggregate roots at once. atomically.
func (g *MonsterTDGame) PlayerDeployMonster(template monster.Template, c BattleGroundColumn) error {
	g.checkPhase(PlayerActionPhase)
	monsterTaken, err := g.PlayerPool.TakeMonster(template.Name)
	if err != nil {
		return err
	}
	m := newMonster(PlayerSide, monsterTaken, NewStraightMovement(1))
	if err := g.PlayerTeam.Deploy(m, c); err != nil {
		g.PlayerPool.ReturnMonster(m.Name)
		return err
	}
	g.deployed = append(g.deployed, m)
	return nil
}

func (g *MonsterTDGame) CancelDeployments() {
	g.checkPhase(PlayerActionPhase)
	for _, m := range g.deployed {
		g.PlayerTeam.leave(m)
		g.PlayerPool.ReturnMonster(m.Name)
	}
	g.deployed = nil
}

func (g *MonsterTDGame) EndPlayerAction() {
	g.checkPhase(PlayerActionPhase)
	g.played = append(g.played, g.deployed...)
	g.deployed = nil
	g.phase = PlayerMovePhase
}

func (g *MonsterTDGame) PlayerTeamMoves() {
	g.checkPhase(PlayerMovePhase)
	g.PlayerTeam.charge()
	g.phase = PlayerAttackPhase
}

func (g *MonsterTDGame) PlayerTeamAttacks() []MonsterAttacked {
	g.checkPhase(PlayerAttackPhase)
	attacks := g.PlayerTeam.attack(g.turn)
	g.collectRewards(attacks)
	g.phase = EnemyMovePhase
	return attacks
}

func (g *MonsterTDGame) collectRewards(attacks []MonsterAttacked) {
	for _, a := range attacks {
		if a.Killed {
			g.MoneyEarned += a.Target.MoneyReward
		}
	}
}

func (g *MonsterTDGame) EnemyTeamMoves() {
	g.checkPhase(EnemyMovePhase)
	g.EnemyTeam.charge()
	g.phase = EnemyAttackPhase
}

// EnemyTeamAttacks is the last step of the turn: afterward it's the player's turn again.
func (g *MonsterTDGame) EnemyTeamAttacks() []MonsterAttacked {
	g.checkPhase(EnemyAttackPhase)
	attacks := g.EnemyTeam.attack(g.turn)
	g.turn++
	g.phase = PlayerActionPhase
	g.printBattleGround()
	return attacks
}

// EnemiesDefeated the player wins when no enemy is alive.
func (g *MonsterTDGame) EnemiesDefeated() bool {
	return !g.EnemyTeam.AnyAlive()
}

// EnemyReachedBase the player loses when a living enemy walks past row 0.
func (g *MonsterTDGame) EnemyReachedBase() bool {
	for _, m := range g.EnemyTeam.Monsters {
		if m.IsAlive() && m.CurrentPosition.Row < 0 {
			return true
		}
	}
	return false
}

// End battle functions

type Kills struct {
	Name   string
	Reward campaign.Money
	Count  int
}

func (k Kills) Total() campaign.Money {
	return k.Reward * campaign.Money(k.Count)
}

func (g *MonsterTDGame) EnemiesKilled() []Kills {
	var kills []Kills
	for _, m := range g.EnemyTeam.Monsters {
		if m.IsAlive() {
			continue
		}
		i := slices.IndexFunc(kills, func(k Kills) bool {
			return k.Name == m.Name && k.Reward == m.MoneyReward
		})
		if i < 0 {
			kills = append(kills, Kills{Name: m.Name, Reward: m.MoneyReward})
			i = len(kills) - 1
		}
		kills[i].Count++
	}
	return kills
}

func (g *MonsterTDGame) Survivors() []string {
	var names []string
	for _, m := range g.played {
		if m.IsAlive() {
			names = append(names, m.Name)
		}
	}
	return names
}

func (g *MonsterTDGame) RemainingPool() campaign.PlayerPool {
	pool := g.PlayerPool.Clone()
	for _, m := range g.deployed {
		pool.ReturnMonster(m.Name)
	}
	for _, name := range g.Survivors() {
		pool.ReturnMonster(name)
	}
	return *pool
}

func (g *MonsterTDGame) printBattleGround() {
	for _, m := range g.EnemyTeam.Monsters {
		debug.Printf("enemy %s at row %d column %d, life %d/%d", m.Name,
			m.CurrentPosition.Row, m.CurrentPosition.Column, m.HealthPoints, m.MaxLife)
	}
	for _, m := range g.PlayerTeam.Monsters {
		debug.Printf("player %s at row %d column %d, life %d/%d", m.Name,
			m.CurrentPosition.Row, m.CurrentPosition.Column, m.HealthPoints, m.MaxLife)
	}
}

func (g *MonsterTDGame) GetLeveL() int {
	return g.level
}

type BattleStarted struct {
	DomainEvent
}
