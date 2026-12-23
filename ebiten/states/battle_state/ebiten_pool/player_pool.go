package ebiten_pool

import (
	"canon-tower-defense/ebiten/ebiten_sprite"
	"canon-tower-defense/game/campaign"
	"canon-tower-defense/game/monster"

	"github.com/hajimehoshi/ebiten/v2"
)

// PoolYPlacement is the row below the deploy squares (where the canon button used to be).
const PoolYPlacement float64 = 650
const poolSlotWidth float64 = 70
const poolLeftMargin float64 = 45

// the "xN" count box, below the monster
const countYOffset = 25
const countWidth, countHeight = 60, 16

// EbitenPlayerPool shows the monsters the player can deploy. They're dragged onto the deploy squares.
type EbitenPlayerPool struct {
	entries []*poolEntry
	dragged *poolEntry
}

func NewEbitenPlayerPool(pool *campaign.PlayerPool) *EbitenPlayerPool {
	entries := make([]*poolEntry, 0, len(pool.AvailableMonsters))
	for i := range pool.AvailableMonsters {
		home := ebiten_sprite.ScreenCoordinate{
			X: poolLeftMargin + poolSlotWidth*float64(i),
			Y: PoolYPlacement,
		}
		entries = append(entries, newPoolEntry(pool, i, home))
	}
	return &EbitenPlayerPool{entries: entries}
}

// StrokeStart starts dragging the monster under the stroke, if any. Returns whether one was grabbed.
func (ep *EbitenPlayerPool) StrokeStart(st ebiten_sprite.Stroke) bool {
	for _, e := range ep.entries {
		if e.startDrag(st) {
			ep.dragged = e
			return true
		}
	}
	return false
}

func (ep *EbitenPlayerPool) Update() {
	for _, e := range ep.entries {
		e.update()
	}
}

// Dragging reports whether a monster is being dragged and where the pointer is.
func (ep *EbitenPlayerPool) Dragging() (x, y int, dragging bool) {
	if ep.dragged == nil {
		return 0, 0, false
	}
	return ep.dragged.lastX, ep.dragged.lastY, true
}

// Dropped returns the template of the dragged monster on the frame it's released.
func (ep *EbitenPlayerPool) Dropped() (template monster.Template, x, y int, dropped bool) {
	if ep.dragged == nil || !ep.dragged.stroke.IsJustReleased() {
		return monster.Template{}, 0, 0, false
	}
	return ep.dragged.template(), ep.dragged.lastX, ep.dragged.lastY, true
}

// ReleaseDrag sends the dragged monster back to the pool.
func (ep *EbitenPlayerPool) ReleaseDrag() {
	if ep.dragged != nil {
		ep.dragged.releaseDrag()
		ep.dragged = nil
	}
}

func (ep *EbitenPlayerPool) Draw(screen *ebiten.Image) {
	for _, e := range ep.entries {
		e.drawCount(screen)
		if e != ep.dragged {
			e.draw(screen)
		}
	}
	// the dragged one on top of everything else in the pool
	if ep.dragged != nil {
		ep.dragged.draw(screen)
	}
}
