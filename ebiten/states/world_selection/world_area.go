package world_selection

import (
	"canon-tower-defense/ebiten/constants"
	"canon-tower-defense/ebiten/ebiten_sound"
	"canon-tower-defense/game/campaign"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	hoverBorder = 4
	lockedLabel = "???"
)

// areaRects are the four quarters of the map, in the order of the worlds.
var areaRects = []image.Rectangle{
	image.Rect(0, 0, constants.ScreenWidth/2, constants.ScreenHeight/2),
	image.Rect(constants.ScreenWidth/2, 0, constants.ScreenWidth, constants.ScreenHeight/2),
	image.Rect(0, constants.ScreenHeight/2, constants.ScreenWidth/2, constants.ScreenHeight),
	image.Rect(constants.ScreenWidth/2, constants.ScreenHeight/2, constants.ScreenWidth, constants.ScreenHeight),
}

type worldArea struct {
	rect   image.Rectangle
	world  campaign.World // empty when it's locked
	locked bool
	hover  bool
}

func newOpenArea(rect image.Rectangle, world campaign.World) *worldArea {
	return &worldArea{rect: rect, world: world}
}

func newLockedArea(rect image.Rectangle) *worldArea {
	return &worldArea{rect: rect, locked: true}
}

func newWorldAreas(session *campaign.Session) []*worldArea {
	worlds := session.Worlds()
	areas := make([]*worldArea, 0, len(areaRects))
	for i, rect := range areaRects {
		if i < len(worlds) && session.IsWorldUnlocked(worlds[i]) {
			areas = append(areas, newOpenArea(rect, worlds[i]))
		} else {
			areas = append(areas, newLockedArea(rect))
		}
	}
	return areas
}

func (a *worldArea) IsSelectedBy(p image.Point) bool {
	return !a.locked && p.In(a.rect)
}

func (a *worldArea) Update(p image.Point) {
	hover := a.IsSelectedBy(p)
	if hover && !a.hover {
		ebiten_sound.Play(ebiten_sound.HoverLevel)
	}
	a.hover = hover
}

func (a *worldArea) Draw(screen, fog *ebiten.Image, fogFrame int) {
	if a.locked {
		a.drawFog(screen, fog, fogFrame)
	}
	if a.hover {
		vector.StrokeRect(screen,
			float32(a.rect.Min.X+hoverBorder/2), float32(a.rect.Min.Y+hoverBorder/2),
			float32(a.rect.Dx()-hoverBorder), float32(a.rect.Dy()-hoverBorder),
			hoverBorder, color.White, false)
	}
}

func (a *worldArea) drawFog(screen, fog *ebiten.Image, frame int) {
	piece := a.rect.Add(image.Pt(frame*constants.ScreenWidth, 0))
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(a.rect.Min.X), float64(a.rect.Min.Y))
	screen.DrawImage(fog.SubImage(piece).(*ebiten.Image), op)
}
