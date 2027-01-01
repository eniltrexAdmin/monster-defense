package campaign

const InitialMoney Money = 10

type Money int

type Session struct {
	worlds          []World
	completedLevels map[Level]bool
	CurrentMoney    Money
	PlayerMonsters  PlayerPool
}

func NewSession(worlds []World) Session {
	return Session{
		worlds:          worlds,
		completedLevels: make(map[Level]bool),
		CurrentMoney:    InitialMoney,
		PlayerMonsters:  NewPlayerPool(),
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
	if world.number == 1 {
		return true
	}
	previous := s.worlds[world.number-2] // world 1 is at index 0
	return s.IsLevelCompleted(previous.lastLevel())
}

func (s *Session) IsLevelUnlocked(level Level) bool {
	if level.isFirst() {
		return s.IsWorldUnlocked(level.world)
	}
	return s.IsLevelCompleted(level.previous())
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
