package campaign

const InitialMoney Money = 10
const devMoney Money = 1000

type Money int

type Session struct {
	worlds           []World
	completedLevels  map[Level]bool
	CurrentMoney     Money
	PlayerMonsters   PlayerPool
	progressStrategy progressStrategy
}

func NewSession(worlds []World) Session {
	return newSession(worlds, InitialMoney, regularProgress{})
}

func NewDevSession(worlds []World) Session {
	return newSession(worlds, devMoney, openProgress{})
}

func newSession(worlds []World, money Money, rules progressStrategy) Session {
	return Session{
		worlds:           worlds,
		completedLevels:  make(map[Level]bool),
		progressStrategy: rules,
		CurrentMoney:     money,
		PlayerMonsters:   NewPlayerPool(),
	}
}

func (s *Session) Worlds() []World { return s.worlds }

func (s *Session) ReturnPlayerPool(remaining PlayerPool) {
	s.PlayerMonsters = remaining
}

func (s *Session) IsLevelCompleted(level Level) bool {
	return s.completedLevels[level]
}

func (s *Session) IsWorldUnlocked(world World) bool {
	return s.progressStrategy.isWorldUnlocked(s, world)
}

func (s *Session) IsLevelUnlocked(level Level) bool {
	return s.progressStrategy.isLevelUnlocked(s, level)
}

// CompleteLevel registers a win: the level is done, the money is paid and the monsters left come back.
func (s *Session) CompleteLevel(level Level, earned Money, remaining PlayerPool) {
	s.completedLevels[level] = true
	s.CurrentMoney += earned
	s.ReturnPlayerPool(remaining)
}

func (s *Session) HighestCompletedLevel() int {
	return len(s.completedLevels)
}
