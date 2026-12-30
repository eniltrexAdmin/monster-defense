package campaign

const InitialMoney Money = 10

type Money int

type Session struct {
	CompletedLevels []bool
	CurrentMoney    Money
	PlayerMonsters  PlayerPool
}

func NewSession(totalLevels int) Session {
	return Session{
		CompletedLevels: make([]bool, totalLevels),
		CurrentMoney:    InitialMoney,
		PlayerMonsters:  NewPlayerPool(),
	}
}

func (s *Session) FinishBattle(remaining PlayerPool) {
	s.PlayerMonsters = remaining
}

func (s *Session) IsLevelCompleted(level int) bool {
	return level >= 1 && level <= len(s.CompletedLevels) && s.CompletedLevels[level-1]
}

func (s *Session) IsLevelUnlocked(level int) bool {
	return level == 1 || s.IsLevelCompleted(level-1)
}

func (s *Session) CompleteLevel(level int, moneyEarned Money) Money {
	var bonus Money
	if !s.IsLevelCompleted(level) {
		bonus = moneyEarned / 10
	}
	if level >= 1 && level <= len(s.CompletedLevels) {
		s.CompletedLevels[level-1] = true
	}
	s.CurrentMoney += moneyEarned + bonus
	return bonus
}

func (s *Session) HighestCompletedLevel() int {
	hlc := 0
	for _, completed := range s.CompletedLevels {
		if completed {
			hlc = hlc + 1
		}
	}
	return hlc
}
