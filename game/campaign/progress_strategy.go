package campaign

type progressStrategy interface {
	isWorldUnlocked(s *Session, world World) bool
	isLevelUnlocked(s *Session, level Level) bool
	isOfferUnlocked(s *Session, offer ShopOffer) bool
}

type regularProgress struct{}

func (regularProgress) isWorldUnlocked(s *Session, world World) bool {
	if world.number == 1 {
		return true
	}
	previous := s.worlds[world.number-2] // world 1 is at index 0
	return s.IsLevelCompleted(previous.lastLevel())
}

func (regularProgress) isLevelUnlocked(s *Session, level Level) bool {
	if level.isFirst() {
		return s.IsWorldUnlocked(level.world)
	}
	return s.IsLevelCompleted(level.previous())
}

func (regularProgress) isOfferUnlocked(s *Session, offer ShopOffer) bool {
	return s.HighestCompletedLevel() >= offer.RequiredLevel
}

type openProgress struct{}

func (openProgress) isWorldUnlocked(*Session, World) bool     { return true }
func (openProgress) isLevelUnlocked(*Session, Level) bool     { return true }
func (openProgress) isOfferUnlocked(*Session, ShopOffer) bool { return true }
