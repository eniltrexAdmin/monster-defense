package campaign

type Level struct {
	world  World
	number int
}

func (l Level) World() World { return l.world }

func (l Level) Number() int { return l.number }

func (l Level) isFirst() bool { return l.number == 1 }

func (l Level) previous() Level { return Level{world: l.world, number: l.number - 1} }
