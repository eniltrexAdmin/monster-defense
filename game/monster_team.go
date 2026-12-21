package game

import "sort"

// at some point just having one index should suffice:
// satting the "goal" like 6 or 7, and total rows
// so a monster i from -5 to goal, when it's on 0 or more it's visible

//9 Rows 5  columns
//  0 1 2 3 4
//9
//8
//7            6 Visible rows
//6                              VisibleRow := total Visible mt.LevelRows - gameRow - 1
//5           0                     x = 6 - 5 - 1  = 0
//4           1                     x = 6 - 4 - 1 = 1
//3           2                     x = 6 - 3 -1 = 2
//2           3
//1           4
//0           5                     x = 6 -0 -1 = 5

// MonsterTeam is used for both sides: the enemy team and the player team.
// Both teams point to the same Battleground.
type MonsterTeam struct {
	Battleground *Battleground
	Side         Side
	Monsters     []*Monster
}

func NewMonsterTeam(bg *Battleground, side Side) MonsterTeam {
	return MonsterTeam{
		Battleground: bg,
		Side:         side,
	}
}

func NewEnemyTeam(bg *Battleground) MonsterTeam {
	return NewMonsterTeam(bg, EnemySide)
}

func NewPlayerTeam(bg *Battleground) MonsterTeam {
	return NewMonsterTeam(bg, PlayerSide)
}

// AddMonster puts a new monster of this team on the battleground.
// It fails if the position is out of the board or already taken by any monster.
func (mt *MonsterTeam) AddMonster(indexRow, indexColumn int, m MonsterTemplate) error {
	p := Position{Row: BattleGroundRow(indexRow), Column: BattleGroundColumn(indexColumn)}
	if err := mt.Battleground.checkDeployPosition(mt.Side, p); err != nil {
		return err
	}
	monster := newMonster(mt.Side, m)
	if err := mt.Battleground.place(monster, p); err != nil {
		return err
	}
	mt.Monsters = append(mt.Monsters, monster)
	return nil
}

// MustAddMonster puts a new monster of this team on the battleground.
// It panics if the position is out of the board or already taken by any monster.
func (mt *MonsterTeam) MustAddMonster(indexRow, indexColumn int, m MonsterTemplate) {
	p := Position{Row: BattleGroundRow(indexRow), Column: BattleGroundColumn(indexColumn)}
	if err := mt.Battleground.checkDeployPosition(mt.Side, p); err != nil {
		panic(err)
	}
	monster := newMonster(mt.Side, m)
	if err := mt.Battleground.place(monster, p); err != nil {
		panic(err)
	}
	mt.Monsters = append(mt.Monsters, monster)
}

// charge moves every living monster of the team. A monster can't move into a cell
// taken by any monster (team mate or opponent): the battleground knows.
// The monsters in front move first, so the ones behind can follow if the front one advanced.
// A player monster that walks past the last visible row leaves the battle: it's removed
// from the battleground and from the team.
func (mt *MonsterTeam) charge() {
	for _, monster := range mt.frontFirst() {
		if !monster.IsAlive() {
			continue
		}
		monster.Move(mt.Battleground)
		if mt.Side == PlayerSide && monster.CurrentRow >= mt.Battleground.VisibleRows {
			mt.leave(monster)
		}
	}
}

// leave takes the monster out of the battleground and out of the team.
func (mt *MonsterTeam) leave(m *Monster) {
	mt.Battleground.remove(m)
	for i, teamMate := range mt.Monsters {
		if teamMate == m {
			mt.Monsters = append(mt.Monsters[:i], mt.Monsters[i+1:]...)
			return
		}
	}
}

// frontFirst returns the monsters ordered from the most advanced to the least, given the team's direction.
func (mt *MonsterTeam) frontFirst() []*Monster {
	ordered := make([]*Monster, len(mt.Monsters))
	copy(ordered, mt.Monsters)
	dir := mt.Side.rowDirection()
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].CurrentRow*dir > ordered[j].CurrentRow*dir
	})
	return ordered
}

// MonsterAttacked tells the UI who hit whom, so it can play the attack and hit animations.
type MonsterAttacked struct {
	Attacker *Monster
	Target   *Monster
	Damage   HP
	Killed   bool
}

// attack: every living monster of the team hits the opponent right in front of it (same column,
// next row in its direction), if there's one. Each monster can only be hit once per turn.
// Dead monsters are removed from the battleground, so they stop blocking.
func (mt *MonsterTeam) attack(turn Turn) []MonsterAttacked {
	var attacks []MonsterAttacked
	dir := mt.Side.rowDirection()
	for _, attacker := range mt.frontFirst() {
		if !attacker.IsAlive() {
			continue
		}
		front := Position{Row: attacker.CurrentRow + dir, Column: attacker.CurrentColumn}
		target := mt.Battleground.MonsterAt(front)
		if target == nil || target.Side == attacker.Side {
			continue
		}
		before := target.HealthPoints
		if !target.Hit(attacker, turn) {
			continue
		}
		killed := !target.IsAlive()
		if killed {
			mt.Battleground.remove(target)
		}
		attacks = append(attacks, MonsterAttacked{
			Attacker: attacker,
			Target:   target,
			Damage:   before - target.HealthPoints,
			Killed:   killed,
		})
	}
	return attacks
}

func (mt *MonsterTeam) AnyAlive() bool {
	for _, m := range mt.Monsters {
		if m.IsAlive() {
			return true
		}
	}
	return false
}
