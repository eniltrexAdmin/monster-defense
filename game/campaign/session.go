package campaign

const InitialMoney Money = 10

type Money int

type Session struct {
	totalLevels     int
	completedLevels map[Level]bool
	CurrentMoney    Money
	PlayerMonsters  PlayerPool
}

func NewSession(totalLevels int) Session {
	return Session{
		totalLevels:     totalLevels,
		completedLevels: make(map[Level]bool, totalLevels),
		CurrentMoney:    InitialMoney,
		PlayerMonsters:  NewPlayerPool(),
	}
}

func (s *Session) Levels() []Level {
	levels := make([]Level, 0, s.totalLevels)
	for n := 1; n <= s.totalLevels; n++ {
		levels = append(levels, NewLevel(n))
	}
	return levels
}

func (s *Session) ReturnPlayerPool(remaining PlayerPool) {
	s.PlayerMonsters = remaining
}

func (s *Session) IsLevelCompleted(level Level) bool {
	return s.completedLevels[level]
}

func (s *Session) IsLevelUnlocked(level Level) bool {
	return level.isFirst() || s.IsLevelCompleted(level.previous())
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
