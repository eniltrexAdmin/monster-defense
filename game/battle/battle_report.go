package battle

import (
	"canon-tower-defense/game/campaign"
	"slices"
)

// VictoryReport is everything the victory screen shows.
type VictoryReport struct {
	StartingMoney campaign.Money
	Kills         []Kills
	FirstWinBonus campaign.Money
	TotalMoney    campaign.Money
	Survivors     []string
}

type Kills struct {
	Name   string
	Reward campaign.Money
	Count  int
}

func (k Kills) Total() campaign.Money {
	return k.Reward * campaign.Money(k.Count)
}

func (g *Battle) VictoryReport() VictoryReport {
	return VictoryReport{
		StartingMoney: g.startingMoney,
		Kills:         g.enemiesKilled(),
		FirstWinBonus: g.firstWinBonus(),
		TotalMoney:    g.CurrentMoney(),
		Survivors:     g.survivors(),
	}
}

// End battle functions
func (g *Battle) RegisterWin(sess *campaign.Session) {
	sess.CompleteLevel(g.level, g.moneyEarned+g.firstWinBonus(), g.remainingPool())
}

// ReturnMonsters ends the battle without a win: the monsters left go back to the session.
func (g *Battle) ReturnMonsters(sess *campaign.Session) {
	sess.ReturnPlayerPool(g.remainingPool())
}

func (g *Battle) CurrentMoney() campaign.Money {
	return g.startingMoney + g.moneyEarned + g.firstWinBonus()
}

func (g *Battle) firstWinBonus() campaign.Money {
	if !g.firstTime || !g.EnemiesDefeated() {
		return 0
	}
	return g.moneyEarned / 4
}

func (g *Battle) remainingPool() campaign.PlayerPool {
	pool := g.PlayerPool.Clone()
	for _, m := range g.deployed {
		pool.ReturnMonster(m.Name)
	}
	for _, name := range g.survivors() {
		pool.ReturnMonster(name)
	}
	return *pool
}

func (g *Battle) enemiesKilled() []Kills {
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

func (g *Battle) survivors() []string {
	var names []string
	for _, m := range g.played {
		if m.IsAlive() {
			names = append(names, m.Name)
		}
	}
	return names
}
