package ebiten_pool

import (
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/ebiten/states/battle_state/ebiten_monster"
	"canon-tower-defense/game/campaign"
	"canon-tower-defense/game/monster"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

const unavailableAlpha float32 = 0.3

// poolEntry is one monster type of the pool: its idle animation, draggable, and how many are left.
type poolEntry struct {
	pool   *campaign.PlayerPool
	index  int
	home   ebiten_sprite.ScreenCoordinate
	sprite *ebiten_sprite.EbitenAnimatedSprite

	stroke       ebiten_sprite.Stroke
	lastX, lastY int
}

func newPoolEntry(pool *campaign.PlayerPool, index int, home ebiten_sprite.ScreenCoordinate) *poolEntry {
	am := pool.AvailableMonsters[index]
	images := ebiten_monster.LoadMonsterImagesByName(am.Template().Name)
	sprite := ebiten_sprite.NewFromCentralPoint(home.X, home.Y, images.Idle, 1, 0.1)
	sprite.SetDirectionRow(ebiten_sprite.FacingUp)
	return &poolEntry{
		pool:   pool,
		index:  index,
		home:   home,
		sprite: &sprite,
	}
}

func (pe *poolEntry) template() monster.Template {
	return pe.pool.AvailableMonsters[pe.index].Template()
}

func (pe *poolEntry) available() int {
	return pe.pool.AvailableMonsters[pe.index].Available()
}

// startDrag grabs the monster if the stroke started on it and there's one left.
func (pe *poolEntry) startDrag(st ebiten_sprite.Stroke) bool {
	x, y := st.CurrentPosition()
	if pe.available() <= 0 || !image.Pt(x, y).In(pe.sprite.GetRectangle()) {
		return false
	}
	pe.stroke = st
	pe.lastX, pe.lastY = x, y
	return true
}

func (pe *poolEntry) update() {
	pe.sprite.Update()
	if pe.stroke == nil {
		return
	}
	// a released touch has no position anymore: keep the last one known.
	if !pe.stroke.IsJustReleased() {
		pe.lastX, pe.lastY = pe.stroke.CurrentPosition()
	}
	dx, dy := pe.stroke.DragDelta()
	if !pe.stroke.IsJustReleased() {
		pe.sprite.SetPosition(ebiten_sprite.ScreenCoordinate{X: pe.home.X + dx, Y: pe.home.Y + dy})
	}
}

func (pe *poolEntry) releaseDrag() {
	pe.stroke = nil
	pe.sprite.SetPosition(pe.home)
}

func (pe *poolEntry) draw(screen *ebiten.Image) {
	if pe.available() > 0 {
		pe.sprite.Draw(screen)
	} else {
		pe.sprite.DrawWithFade(screen, unavailableAlpha)
	}
}

// drawCount draws "xN" below the monster's home position (not below the dragged sprite).
func (pe *poolEntry) drawCount(screen *ebiten.Image) {
	label := fmt.Sprintf("x%d", pe.available())
	x, y := int(pe.home.X), int(pe.home.Y)+countYOffset
	gui_helpers.DrawTextCentered(screen, label, basicfont.Face7x13, 1, image.Rect(x-countWidth/2, y, x+countWidth/2, y+countHeight), color.White)
}
