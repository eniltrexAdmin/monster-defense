package campaign

import "fmt"

type World struct {
	name        string
	number      int
	totalLevels int
}

func NewWorld(name string, number, totalLevels int) World {
	if number < 1 || totalLevels < 1 {
		panic(fmt.Sprintf("invalid world %s with %d levels", name, totalLevels))
	}
	return World{name: name, number: number, totalLevels: totalLevels}
}

func (w World) Name() string { return w.name }

func (w World) Number() int { return w.number }

func (w World) Levels() []Level {
	levels := make([]Level, 0, w.totalLevels)
	for n := 1; n <= w.totalLevels; n++ {
		levels = append(levels, Level{world: w, number: n})
	}
	return levels
}

func (w World) lastLevel() Level { return Level{world: w, number: w.totalLevels} }
