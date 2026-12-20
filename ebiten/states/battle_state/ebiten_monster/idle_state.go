package ebiten_monster

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type MonsterIdleState struct {
	context *EbitenMonster
}

func NewIdleState(context *EbitenMonster) *MonsterIdleState {
	context.setAnimation(context.animationsSprites.Idle, 1, context.sprite.Position())
	return &MonsterIdleState{context: context}
}

func (m *MonsterIdleState) draw(screen *ebiten.Image) {
	m.context.sprite.Draw(screen)
}

func (m *MonsterIdleState) update() {
	m.context.sprite.Update()
}

func (m *MonsterIdleState) stateName() string {
	return "Idle State"
}

func (m *MonsterIdleState) busy() bool {
	return false
}
