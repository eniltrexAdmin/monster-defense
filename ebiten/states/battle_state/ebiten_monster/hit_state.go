package ebiten_monster

import (
	"canon-tower-defense/ebiten/ebiten_sound"
	"github.com/hajimehoshi/ebiten/v2"
)

// MonsterHitState plays the hit animation once, then idles, or dies if the hit killed it.
type MonsterHitState struct {
	context *EbitenMonster
}

func NewMonsterHitState(context *EbitenMonster) *MonsterHitState {
	context.setAnimation(context.animationsSprites.Hit, 1.1, context.sprite.Position())
	context.lifeLine.SetCurrentLife(int(context.monster.HealthPoints))

	ebiten_sound.Play(context.soundEffects.Hit)

	return &MonsterHitState{context: context}
}

func (m *MonsterHitState) draw(screen *ebiten.Image) {
	m.context.sprite.Draw(screen)
	m.context.lifeLine.Draw(screen)
}

func (m *MonsterHitState) update() {
	m.context.sprite.Update()
	if m.context.sprite.CompletedLoops() < 1 {
		return
	}
	if m.context.monster.IsAlive() {
		m.context.setState(NewIdleState(m.context))
	} else {
		m.context.setState(NewMonsterDeadState(m.context))
	}
}

func (m *MonsterHitState) stateName() string {
	return "hit State"
}

func (m *MonsterHitState) busy() bool {
	return true
}
