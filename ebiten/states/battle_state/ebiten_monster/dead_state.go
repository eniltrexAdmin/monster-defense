package ebiten_monster

import (
	"canon-tower-defense/ebiten/ebiten_sound"

	"github.com/hajimehoshi/ebiten/v2"
)

const DyingFadeOutSpeed = 0.02

type MonsterDeadState struct {
	context *EbitenMonster
	fadeOut float32
}

func NewMonsterDeadState(context *EbitenMonster) *MonsterDeadState {
	context.setAnimation(context.animationsSprites.Dead, 1.1, context.sprite.Position())

	ebiten_sound.Play(context.soundEffects.Dead)

	return &MonsterDeadState{
		context: context,
		fadeOut: 1,
	}
}

func (m *MonsterDeadState) draw(screen *ebiten.Image) {
	m.context.sprite.DrawWithFade(screen, m.fadeOut)
}

func (m *MonsterDeadState) update() {
	if !m.context.sprite.UpdateOnce() {
		return
	}
	m.fadeOut -= DyingFadeOutSpeed
	if m.fadeOut < 0 {
		m.fadeOut = 0
	}
}

func (m *MonsterDeadState) stateName() string {
	return "Dead State"
}

func (m *MonsterDeadState) busy() bool {
	return m.context.sprite.CompletedLoops() < 1
}
