package ebiten_monster

import (
	"canon-tower-defense/debug"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/game/battle"
	"canon-tower-defense/game/monster"

	"github.com/hajimehoshi/ebiten/v2"
)

const animationSpeed = 0.1

type EbitenMonsterAnimationsSprites struct {
	Idle   ebiten_sprite.AnimatedSpriteSheet // also used while moving
	Move   ebiten_sprite.AnimatedSpriteSheet
	Hit    ebiten_sprite.AnimatedSpriteSheet
	Dead   ebiten_sprite.AnimatedSpriteSheet
	Attack ebiten_sprite.AnimatedSpriteSheet
}

type EbitenMonsterSoundEffects struct {
	Hit  ebiten_sound.Sound
	Dead ebiten_sound.Sound
}

type EbitenMonsterState interface {
	draw(screen *ebiten.Image)
	update()
	stateName() string
	// busy: the monster is playing an animation the turn has to wait for.
	busy() bool
}

type EbitenMonster struct {
	state             EbitenMonsterState
	monster           *battle.Monster
	layout            BoardLayout
	sprite            *ebiten_sprite.EbitenAnimatedSprite
	animationsSprites EbitenMonsterAnimationsSprites
	soundEffects      EbitenMonsterSoundEffects
	lifeLine          *LifeLine
	damageText        *DamageText // nil when there's nothing to show
}

func NewEbitenMonster(monster *battle.Monster, layout BoardLayout) *EbitenMonster {
	c := &EbitenMonster{
		monster:           monster,
		layout:            layout,
		animationsSprites: LoadMonsterImages(monster),
		soundEffects:      LoadMonsterSounds(monster),
	}

	c.setAnimation(c.animationsSprites.Idle, 1, layout.Center(monster))
	c.state = NewIdleState(c)

	ll := NewLifeLineFromRectangle(int(monster.MaxLife), c.sprite.GetRectangle())
	c.lifeLine = &ll

	return c
}

// facing: enemies walk down the screen, the player team walks up.
func (e *EbitenMonster) facing() int {
	if e.monster.Side == battle.PlayerSide {
		return ebiten_sprite.FacingUp
	}
	return ebiten_sprite.FacingDown
}

// setAnimation swaps the sprite for another animation, centred at `at`, facing the team's direction.
func (e *EbitenMonster) setAnimation(a ebiten_sprite.AnimatedSpriteSheet, scale float64, at ebiten_sprite.ScreenCoordinate) {
	sprite := ebiten_sprite.NewFromCentralPoint(at.X, at.Y, a, scale, animationSpeed)
	sprite.SetDirectionRow(e.facing())
	e.sprite = &sprite
}

func (e *EbitenMonster) setState(state EbitenMonsterState) {
	debug.Printf("%s transitioning to : %s", e.monster.Name, state.stateName())
	e.state = state
}

func (e *EbitenMonster) Draw(screen *ebiten.Image) {
	e.state.draw(screen)
	if e.damageText != nil {
		e.damageText.Draw(screen)
	}
}

func (e *EbitenMonster) Update() {
	e.state.update()
	e.lifeLine.Update(e.sprite.GetRectangle())
	if e.damageText != nil {
		e.damageText.Update()
		if e.damageText.Done() {
			e.damageText = nil
		}
	}
}

// MoveToBoardPosition walks the sprite to where the domain monster is now (after the team moved).
func (e *EbitenMonster) MoveToBoardPosition() {
	if !e.monster.IsAlive() {
		return
	}
	destination := e.layout.Center(e.monster)
	if destination == e.sprite.Position() {
		return
	}
	e.setState(NewMonsterMoveState(e, destination))
}

// Attack plays the attack animation once.
func (e *EbitenMonster) Attack() {
	e.setState(NewMonsterAttackState(e))
}

// Hit plays the hit animation once, updates the life line and shows the damage taken; then idles or dies.
func (e *EbitenMonster) Hit(damage monster.HP, killed bool) {
	e.damageText = NewDamageText(damage, e.sprite.GetRectangle())
	e.setState(NewMonsterHitState(e, killed))
}

func (e *EbitenMonster) IsBusy() bool {
	return e.state.busy()
}
