package ebiten_monster

import (
	"canon-tower-defense/ebiten/ebiten_sprite"

	"github.com/hajimehoshi/ebiten/v2"
)

const MovementSpeed float64 = 2

// MonsterMoveState walks to the destination using the idle (fly) animation.
type MonsterMoveState struct {
	context     *EbitenMonster
	destination ebiten_sprite.ScreenCoordinate
}

func NewMonsterMoveState(context *EbitenMonster, destination ebiten_sprite.ScreenCoordinate) *MonsterMoveState {
	context.setAnimation(context.animationsSprites.Move, 1, context.sprite.Position())
	return &MonsterMoveState{
		context:     context,
		destination: destination,
	}
}

func (m *MonsterMoveState) draw(screen *ebiten.Image) {
	m.context.sprite.Draw(screen)
}

func (m *MonsterMoveState) update() {
	m.context.sprite.Move(m.destination, MovementSpeed)
	m.context.sprite.Update()
	if m.context.sprite.Position() == m.destination {
		m.context.setState(NewIdleState(m.context))
	}
}

func (m *MonsterMoveState) stateName() string {
	return "Moving"
}

func (m *MonsterMoveState) busy() bool {
	return true
}
