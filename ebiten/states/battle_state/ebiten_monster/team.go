package ebiten_monster

import (
	"canon-tower-defense/game/battle"

	"github.com/hajimehoshi/ebiten/v2"
)

// EbitenMonsterTeam draws one game.MonsterTeam (enemy or player).
type EbitenMonsterTeam struct {
	team      *battle.MonsterTeam
	layout    BoardLayout
	monsters  []*EbitenMonster
	byMonster map[*battle.Monster]*EbitenMonster
}

func NewEbitenMonsterTeam(team *battle.MonsterTeam, layout BoardLayout) *EbitenMonsterTeam {
	emt := &EbitenMonsterTeam{
		team:      team,
		layout:    layout,
		byMonster: make(map[*battle.Monster]*EbitenMonster),
	}
	emt.Sync()
	return emt
}

// Sync adds a sprite for every domain monster that doesn't have one yet
// (e.g. when the player deploys a new monster).
func (emt *EbitenMonsterTeam) Sync() {
	for _, m := range emt.team.Monsters {
		if _, exists := emt.byMonster[m]; exists {
			continue
		}
		em := NewEbitenMonster(m, emt.layout)
		emt.monsters = append(emt.monsters, em)
		emt.byMonster[m] = em
	}
}

// Find returns the sprite of a domain monster, or nil.
func (emt *EbitenMonsterTeam) Find(m *battle.Monster) *EbitenMonster {
	return emt.byMonster[m]
}

func (emt *EbitenMonsterTeam) Draw(screen *ebiten.Image) {
	for _, m := range emt.monsters {
		m.Draw(screen)
	}
}

func (emt *EbitenMonsterTeam) Update() {
	for _, m := range emt.monsters {
		m.Update()
	}
	emt.removeLeft()
}

// removeLeft drops the sprites of monsters that left the team (e.g. a player monster that
// walked past the visible board), once they finished walking off the screen.
func (emt *EbitenMonsterTeam) removeLeft() {
	inTeam := make(map[*battle.Monster]bool, len(emt.team.Monsters))
	for _, m := range emt.team.Monsters {
		inTeam[m] = true
	}
	kept := emt.monsters[:0]
	for _, em := range emt.monsters {
		if !inTeam[em.monster] && !em.IsBusy() {
			delete(emt.byMonster, em.monster)
			continue
		}
		kept = append(kept, em)
	}
	emt.monsters = kept
}

// MoveToBoardPositions animates every monster to its new domain position.
func (emt *EbitenMonsterTeam) MoveToBoardPositions() {
	for _, m := range emt.monsters {
		m.MoveToBoardPosition()
	}
}

func (emt *EbitenMonsterTeam) IsBusy() bool {
	for _, m := range emt.monsters {
		if m.IsBusy() {
			return true
		}
	}
	return false
}
