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

func (s *Session) CompleteLevel(level int, moneyEarned Money) {
	if level >= 0 && level < len(s.CompletedLevels) {
		s.CompletedLevels[level] = true
	}
	s.CurrentMoney = s.CurrentMoney + moneyEarned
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
