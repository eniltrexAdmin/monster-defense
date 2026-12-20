package game

import (
	"canon-tower-defense/debug"
)

type CanonBuilder struct{}

func (cd CanonBuilder) Create() Canon {
	return BuildCanon(1)
}

type Turn int

type CanonTDGame struct {
	level        int
	Battleground Battleground
	CanonDeck    CanonDeck
	MonsterTeam  MonsterTeam
	CanonBuilder CanonBuilder
	Turns        []UserActions
	playerTurn   bool
}

const TotalLevels int = 20

type LevelGenerator interface {
	Generate(level int) (Battleground, CanonDeck, MonsterTeam)
}

func Start(lg LevelGenerator, level int) CanonTDGame {
	bg, cd, mt := lg.Generate(level)

	return CanonTDGame{
		level:        level,
		Battleground: bg,
		CanonDeck:    cd,
		MonsterTeam:  mt,
		playerTurn:   true,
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
	debug.Printf("Turns: %+v", g.Turns)
	return Turn(len(g.Turns))
}

func (g *CanonTDGame) DeployCannon(column int) {
	if !g.playerTurn {
		panic("its not player turn!")
	}
	c := g.CanonBuilder.Create()
	de := g.CanonDeck.deployCannon(BattleGroundColumn(column), &c)
	g.Turns = append(g.Turns, de)
	g.playerTurn = false
}

func (g *CanonTDGame) MoveCannon(origin, destination int) {
	if !g.playerTurn {
		panic("its not player turn!")
	}
	de, err := g.CanonDeck.MoveCanon(BattleGroundColumn(origin), BattleGroundColumn(destination))
	if err != nil {
		panic(err)
	}
	g.Turns = append(g.Turns, de)
	g.playerTurn = false
}

// HitMonster returns whether the hit counted (see Monster.Hit).
func (g *CanonTDGame) HitMonster(c *Canon, m *Monster) bool {
	debug.Printf("about to damage %d to monster with life %d on turn %d", c.Damage, m.HealthPoints, g.CurrentTurn())
	hit := m.Hit(c, g.CurrentTurn())
	g.printBattleGround()
	return hit
}

func (g *CanonTDGame) MonstersCharge() {
	if g.playerTurn {
		panic("its not monster turn!")
	}
	g.MonsterTeam.charge()
	g.playerTurn = true
}

func (g *CanonTDGame) printBattleGround() {
	for _, monster := range g.MonsterTeam.Monsters {
		debug.Printf("one Monster with max life %d and current life: %d", monster.MaxLife, monster.HealthPoints)
	}
}

func (g *CanonTDGame) GetLeveL() int {
	return g.level
}

// Probably this one is just "Server" not needed
//func (g *CanonTDGame) Fire() {
//	for column, c := range g.CanonDeck.Canons {
//		if c != nil {
//			g.MonsterTeam.DamageMonsters(c, column)
//		}
//	}
//}

type BattleStarted struct {
	DomainEvent
}
