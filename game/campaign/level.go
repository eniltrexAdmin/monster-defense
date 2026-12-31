package campaign

import "fmt"

type Level struct {
	value int
}

func NewLevel(value int) Level {
	if value < 1 {
		panic(fmt.Sprintf("invalid level %d: the first one is 1", value))
	}
	return Level{value: value}
}

func (l Level) Number() int { return l.value }

func (l Level) isFirst() bool { return l.value == 1 }

func (l Level) previous() Level { return NewLevel(l.value - 1) }
