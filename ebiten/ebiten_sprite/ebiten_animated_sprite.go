package ebiten_sprite

import (
	"canon-tower-defense/debug"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type ScreenCoordinate struct {
	X float64
	Y float64
}

type AnimatedSpriteSheet struct {
	Image                         *ebiten.Image
	SubImageWidth, SubImageHeight int
	Body                          image.Rectangle
}

func (a AnimatedSpriteSheet) WithBody(width, height, feetY int) AnimatedSpriteSheet {
	minX := (a.SubImageWidth - width) / 2
	a.Body = image.Rect(minX, feetY-height, minX+width, feetY)
	return a
}

func NewAnimatedSpriteSheet(i *ebiten.Image, subImageWidth, subImageHeight int) AnimatedSpriteSheet {
	return AnimatedSpriteSheet{
		Image:          i,
		SubImageWidth:  subImageWidth,
		SubImageHeight: subImageHeight,
		Body:           image.Rect(0, 0, subImageWidth, subImageHeight),
	}
}

func (sc ScreenCoordinate) Equals(sc2 ScreenCoordinate) bool {
	return sc.X == sc2.X && sc.Y == sc2.Y
}

type EbitenAnimatedSprite struct {
	position       *ScreenCoordinate
	Image          *ebiten.Image
	body           image.Rectangle
	imageScale     float64
	subImageWidth  int
	subImageHeight int
	currentFrame   float64
	totalFrames    int
	animationSpeed float64
	completedLoops int
	directionRow   int
	debugColor     color.Color
}

// Sprite sheet rows, each one is the monster facing a direction.
const (
	FacingDown  = 0
	FacingLeft  = 1
	FacingRight = 2
	FacingUp    = 3
)

func NewFromCentralPoint(
	centralX, centralY float64,
	sprite AnimatedSpriteSheet,
	scaleFactor float64,
	animationSpeed float64,
) EbitenAnimatedSprite {
	cp := ScreenCoordinate{
		X: centralX,
		Y: centralY,
	}

	return EbitenAnimatedSprite{
		position:       &cp,
		body:           sprite.Body,
		Image:          sprite.Image,
		imageScale:     scaleFactor,
		subImageWidth:  sprite.SubImageWidth,
		subImageHeight: sprite.SubImageHeight,
		currentFrame:   0,
		totalFrames:    getTotalFrames(sprite.Image, sprite.SubImageWidth),
		animationSpeed: animationSpeed,
		debugColor:     RandomColor(),
	}
}

func getTotalFrames(image *ebiten.Image, subImageWidth int) int {
	imgWidth := image.Bounds().Dx()

	if subImageWidth <= 0 {
		panic("subImageWidth must be greater than 0")
	}

	if imgWidth%subImageWidth != 0 {
		debug.Printf("Warning: Image width %d is not an exact multiple of subImageWidth %d. "+
			"Frames may not cover the entire image.", imgWidth, subImageWidth)
	}
	return imgWidth / subImageWidth
}

func (e *EbitenAnimatedSprite) Position() ScreenCoordinate {
	return *e.position
}

func (e *EbitenAnimatedSprite) SetPosition(c ScreenCoordinate) {
	*e.position = c
}

// size is how big the body is on the screen.
func (e *EbitenAnimatedSprite) size() (float64, float64) {
	return float64(e.body.Dx()) * e.imageScale, float64(e.body.Dy()) * e.imageScale
}

// topLeftCorner is where the body starts on the screen.
func (e *EbitenAnimatedSprite) topLeftCorner() (float64, float64) {
	width, height := e.size()
	return e.position.X - width/2, e.position.Y - height/2
}

func (e *EbitenAnimatedSprite) LinkSprite(e2 *EbitenAnimatedSprite) {
	e.position = e2.position
}

// GetRectangle is the area the body takes on the screen.
func (e *EbitenAnimatedSprite) GetRectangle() image.Rectangle {
	floatX, floatY := e.topLeftCorner()
	width, height := e.size()
	x, y := int(floatX), int(floatY)
	return image.Rect(x, y, x+int(width), y+int(height))
}

func (e *EbitenAnimatedSprite) Move(destination ScreenCoordinate, movementSpeed float64) {
	dx := destination.X - e.position.X
	dy := destination.Y - e.position.Y

	// Limit the movement to the remaining distance
	xMovement := math.Min(math.Abs(dx), movementSpeed) * math.Copysign(1, dx)
	yMovement := math.Min(math.Abs(dy), movementSpeed) * math.Copysign(1, dy)

	e.position.X += xMovement
	e.position.Y += yMovement
}

func (e *EbitenAnimatedSprite) Update() {
	e.currentFrame += e.animationSpeed
	if e.currentFrame >= float64(e.totalFrames) {
		e.currentFrame = 0
		e.completedLoops++
	}
}

// UpdateOnce plays the animation a single time and stays on the last frame.
// Returns whether it has finished.
func (e *EbitenAnimatedSprite) UpdateOnce() bool {
	if e.completedLoops > 0 {
		return true
	}
	e.Update()
	if e.completedLoops > 0 {
		e.currentFrame = float64(e.totalFrames - 1)
		return true
	}
	return false
}

func (e *EbitenAnimatedSprite) Draw(screen *ebiten.Image) {
	e.DrawWithFade(screen, 1)
}

func (e *EbitenAnimatedSprite) DrawWithFade(screen *ebiten.Image, alfa float32) {
	op := ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(alfa)
	// Sheet pixels: make the body's corner the origin, instead of the frame's corner.
	op.GeoM.Translate(-float64(e.body.Min.X), -float64(e.body.Min.Y))
	// From sheet pixels to screen pixels.
	op.GeoM.Scale(e.imageScale, e.imageScale)
	// Screen: put the body where it goes.
	op.GeoM.Translate(e.topLeftCorner())
	screen.DrawImage(e.Image.SubImage(e.getCurrentSubImage()).(*ebiten.Image), &op)
}

// SetDirectionRow picks the row of the sprite sheet (see FacingDown, FacingUp...).
// Sheets that don't have that row fall back to the first one.
func (e *EbitenAnimatedSprite) SetDirectionRow(row int) {
	if row < 0 || (row+1)*e.subImageHeight > e.Image.Bounds().Dy() {
		row = 0
	}
	e.directionRow = row
}

// CompletedLoops is how many times the animation has been played completely.
func (e *EbitenAnimatedSprite) CompletedLoops() int {
	return e.completedLoops
}

func (e *EbitenAnimatedSprite) getCurrentSubImage() image.Rectangle {
	i := int(math.Floor(e.currentFrame))
	initialX := i * e.subImageWidth
	initialY := e.directionRow * e.subImageHeight
	return image.Rect(initialX, initialY, initialX+e.subImageWidth, initialY+e.subImageHeight)
}

func (e *EbitenAnimatedSprite) DrawDebug(screen *ebiten.Image) {
	x, y := e.topLeftCorner()
	width, height := e.size()
	vector.DrawFilledRect(screen,
		float32(x), float32(y), float32(width), float32(height),
		e.debugColor, false)
}
