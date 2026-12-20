package game

import "fmt"

// PlayerPool is the monsters the player can deploy in a level.
// A slice keeps the order the level defines (the order they're shown in).
// Templates are identified by name.
type PlayerPool struct {
	AvailableMonsters []AvailableMonsters
}

type AvailableMonsters struct {
	template    MonsterTemplate
	totalNumber int
}

func (am AvailableMonsters) Template() MonsterTemplate {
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
func (pp *PlayerPool) AddMonsters(t MonsterTemplate, n int) {
	if am := pp.find(t.Name); am != nil {
		am.totalNumber += n
		return
	}
	am := AvailableMonsters{
		template:    t,
		totalNumber: n,
	}
	pp.AvailableMonsters = append(pp.AvailableMonsters, am)
}

func (pp *PlayerPool) find(name string) *AvailableMonsters {
	for i := range pp.AvailableMonsters {
		if pp.AvailableMonsters[i].template.Name == name {
			return &pp.AvailableMonsters[i]
		}
	}
	return nil
}

func (pp *PlayerPool) checkAvailable(name string) error {
	am := pp.find(name)
	if am == nil {
		return fmt.Errorf("monster %s is not in the pool", name)
	}
	if am.totalNumber <= 0 {
		return fmt.Errorf("no %s left in the pool", name)
	}
	return nil
}

// take removes one monster from the pool. Call checkAvailable first.
func (pp *PlayerPool) take(name string) {
	pp.find(name).totalNumber--
}
