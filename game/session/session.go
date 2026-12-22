package session

import "canon-tower-defense/game"

const InitialMoney game.Money = 10

type Session struct {
	CompletedLevels []bool
	CurrentMoney    game.Money
	PlayerMonsters  game.PlayerPool
}

func NewSession(totalLevels int) Session {
	return Session{
		CompletedLevels: make([]bool, totalLevels),
		CurrentMoney:    InitialMoney,
		PlayerMonsters:  game.NewPlayerPool(),
	}
}

func (s *Session) CompleteLevel(level int, moneyEarned game.Money) {
	if level >= 0 && level < len(s.CompletedLevels) {
		s.CompletedLevels[level] = true
	}
	s.CurrentMoney = s.CurrentMoney + moneyEarned
}
