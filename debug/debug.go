// Package debug holds the developer logging. It is off unless the game is built with the "debug" tag:
//
//	go build -tags debug ./ebiten
//
// Without the tag, Enabled is a false constant and the compiler drops the logging code.
package debug

import "log"

func Printf(format string, args ...any) {
	if Enabled {
		log.Printf(format, args...)
	}
}
