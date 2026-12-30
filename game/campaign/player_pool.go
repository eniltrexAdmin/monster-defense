package campaign

import (
	"canon-tower-defense/game/monster"
	"fmt"
	"slices"
)

const MaxMonsterTypes = 5

// PlayerPool is the monsters the player can deploy in a level.
// A slice keeps the order the level defines (the order they're shown in).
// Templates are identified by name.
type PlayerPool struct {
	AvailableMonsters []AvailableMonsters
}

func (pp *PlayerPool) Clone() *PlayerPool {
	return &PlayerPool{AvailableMonsters: slices.Clone(pp.AvailableMonsters)}
}

type AvailableMonsters struct {
	template    monster.Template
	totalNumber int
}

func (am AvailableMonsters) Template() monster.Template {
	return am.template
}

func (am AvailableMonsters) Available() int {
	return am.totalNumber
}

func NewPlayerPool() PlayerPool {
	return PlayerPool{
		AvailableMonsters: make([]AvailableMonsters, 0),
	}
}

// AddMonsters adds n monsters of a template. Adding a template already in the pool adds to its count.
func (pp *PlayerPool) AddMonsters(t monster.Template, n int) error {
	i := pp.slotFor(t.Name)
	if i < 0 {
		return fmt.Errorf("no room for %s: the pool has %d types already", t.Name, MaxMonsterTypes)
	}
	if i == len(pp.AvailableMonsters) {
		pp.AvailableMonsters = append(pp.AvailableMonsters, AvailableMonsters{template: t})
	}
	slot := &pp.AvailableMonsters[i]
	if slot.template.Name != t.Name {
		*slot = AvailableMonsters{template: t} // takes the place of a type that ran out
	}
	slot.totalNumber += n
	return nil
}

func (pp *PlayerPool) find(name string) *AvailableMonsters {
	for i := range pp.AvailableMonsters {
		if pp.AvailableMonsters[i].template.Name == name {
			return &pp.AvailableMonsters[i]
		}
	}
	return nil
}

func (pp *PlayerPool) slotFor(name string) int {
	own := slices.IndexFunc(pp.AvailableMonsters, func(am AvailableMonsters) bool {
		return am.template.Name == name
	})
	if own >= 0 {
		return own
	}
	if len(pp.AvailableMonsters) < MaxMonsterTypes {
		return len(pp.AvailableMonsters)
	}
	return slices.IndexFunc(pp.AvailableMonsters, func(am AvailableMonsters) bool {
		return am.totalNumber == 0
	})
}

func (pp *PlayerPool) HasRoomFor(name string) bool {
	return pp.slotFor(name) >= 0
}

func (pp *PlayerPool) Count(name string) int {
	if am := pp.find(name); am != nil {
		return am.totalNumber
	}
	return 0
}

// TakeMonster gets one monster out of the pool. It fails, and nothing changes, if there's none left.
func (pp *PlayerPool) TakeMonster(name string) (monster.Template, error) {
	am := pp.find(name)
	if am == nil {
		return monster.Template{}, fmt.Errorf("monster %s is not in the pool", name)
	}
	if am.totalNumber <= 0 {
		return monster.Template{}, fmt.Errorf("no %s left in the pool", name)
	}
	am.totalNumber--
	return am.template, nil
}

// ReturnMonster is the opposite of TakeMonster: it puts one monster back.
func (pp *PlayerPool) ReturnMonster(name string) {
	pp.find(name).totalNumber++
}
