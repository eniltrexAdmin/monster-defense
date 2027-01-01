package world_selection

import (
	"canon-tower-defense/ebiten/assets"
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/states"
	"canon-tower-defense/game/campaign"

	"github.com/hajimehoshi/ebiten/v2"
)

const ticksPerFrame = 9

type WorldSelection struct {
	images assets.WorldImages
	areas  []*worldArea
	ticks  int
}

func NewWorldSelection(session *campaign.Session, images assets.WorldImages) *WorldSelection {
	return &WorldSelection{images: images, areas: newWorldAreas(session)}
}

func (s *WorldSelection) Debug() string {
	return "WorldSelection State"
}

func (s *WorldSelection) Update(stack *states.StateStack, keys []ebiten.Key) error {
	s.ticks++
	cursor := ebiten_sprite.CursorPoint()
	for _, area := range s.areas {
		area.Update(cursor)
	}
	stroke, pressed := ebiten_sprite.EbitenStrokeStarted()
	if !pressed {
		return nil
	}
	for _, area := range s.areas {
		if area.IsSelectedBy(stroke.CurrentPosition()) {
			ebiten_sound.Play(ebiten_sound.SelectLevel)
			stack.Switch(stack.StateFactory.LevelSelectionState(area.world))
			return nil
		}
	}
	return nil
}

func (s *WorldSelection) Draw(screen *ebiten.Image) {
	mapFrame := s.currentFrame(s.images.Map)
	piece := screen.Bounds()
	piece.Min.X = mapFrame * constants.ScreenWidth
	piece.Max.X = piece.Min.X + constants.ScreenWidth
	screen.DrawImage(s.images.Map.SubImage(piece).(*ebiten.Image), nil)

	fogFrame := s.currentFrame(s.images.Fog)
	for _, area := range s.areas {
		area.Draw(screen, s.images.Fog, fogFrame)
	}
}

func (s *WorldSelection) currentFrame(sheet *ebiten.Image) int {
	frames := sheet.Bounds().Dx() / constants.ScreenWidth
	return s.ticks / ticksPerFrame % frames
}
