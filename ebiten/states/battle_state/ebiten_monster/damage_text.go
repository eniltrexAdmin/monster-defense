package ebiten_monster

import (
	"canon-tower-defense/ebiten/gui_helpers"
	"canon-tower-defense/game/monster"
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/font/basicfont"
)

const (
	damageTextFadeSpeed = 0.015
	damageTextRiseSpeed = 0.4
	damageTextScale     = 1.5
	damageTextBoxSize   = 40
)

// DamageText shows the damage a monster took, rising a bit and fading out.
type DamageText struct {
	label string
	x, y  float64
	alpha float64
}

func NewDamageText(damage monster.HP, at image.Rectangle) *DamageText {
	return &DamageText{
		label: fmt.Sprintf("-%d", damage),
		x:     float64(at.Max.X),
		y:     float64(at.Min.Y),
		alpha: 1,
	}
}

func (d *DamageText) Done() bool {
	return d.alpha <= 0
}

func (d *DamageText) Update() {
	d.y -= damageTextRiseSpeed
	d.alpha -= damageTextFadeSpeed
	if d.alpha < 0 {
		d.alpha = 0
	}
}

func (d *DamageText) Draw(screen *ebiten.Image) {
	half := damageTextBoxSize / 2
	box := image.Rect(int(d.x)-half, int(d.y)-half, int(d.x)+half, int(d.y)+half)
	clr := color.NRGBA{R: 255, G: 60, B: 60, A: uint8(d.alpha * 255)}
	gui_helpers.DrawTextCentered(screen, d.label, basicfont.Face7x13, damageTextScale, box, clr)
}
