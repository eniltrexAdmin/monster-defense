package constants

import (
	"github.com/hajimehoshi/ebiten/v2/audio"
)

const (
	ScreenWidth  = 450
	ScreenHeight = 800
)

var AudioContext = audio.NewContext(44100)

// BuildStamp is set at build time with:
// -ldflags "-X canon-tower-defense/ebiten/constants.BuildStamp=..."
var BuildStamp = "dev"
