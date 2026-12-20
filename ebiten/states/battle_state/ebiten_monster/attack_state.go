package ebiten_monster

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// MonsterAttackState plays the attack animation once, then goes back to idle.
type MonsterAttackState struct {
	context *EbitenMonster
}

func NewMonsterAttackState(context *EbitenMonster) *MonsterAttackState {
	context.setAnimation(context.animationsSprites.Attack, 1, context.sprite.Position())
	return &MonsterAttackState{context: context}
}

func (m *MonsterAttackState) draw(screen *ebiten.Image) {
	m.context.sprite.Draw(screen)
}

func (m *MonsterAttackState) update() {
	m.context.sprite.Update()
	if m.context.sprite.CompletedLoops() >= 1 {
		m.context.setState(NewIdleState(m.context))
	}
}

func (m *MonsterAttackState) stateName() string {
	return "Attacking"
}

func (m *MonsterAttackState) busy() bool {
	return true
}
