// Package sound plays the cues components make.
package sound

import (
	"sync"
	"testing"

	"github.com/egoist/mygo/audio"
)

// Cue names one sound.
type Cue uint8

const (
	Tap Cue = iota
	Toggle
	Select
	Open
	Close
	Success
	Warning
	Error
	Notify
	Swipe
	cueCount
)

var (
	mu sync.Mutex
	// Test binaries start muted.
	enabled = !testing.Testing()
	sounds  [cueCount]*audio.Sound
)

// Play plays cue when enabled.
func Play(c Cue) {
	if c >= cueCount {
		panic("sound: unknown cue")
	}
	mu.Lock()
	on := enabled
	var s *audio.Sound
	if on {
		if sounds[c] == nil {
			sounds[c] = audio.NewSound(rate, 1, render(scores[c]))
		}
		s = sounds[c]
	}
	mu.Unlock()
	if !on {
		return
	}
	s.NewPlayer().SetVolume(0.5).Play()
}

// PlayNote plays hz when enabled.
func PlayNote(hz float64) {
	mu.Lock()
	on := enabled
	mu.Unlock()
	if !on {
		return
	}
	audio.NewSound(rate, 1, render(tone(hz))).NewPlayer().SetVolume(0.5).Play()
}

// SetEnabled turns every cue on or off.
func SetEnabled(on bool) {
	mu.Lock()
	enabled = on
	mu.Unlock()
}

// Enabled reports whether cues play.
func Enabled() bool {
	mu.Lock()
	defer mu.Unlock()
	return enabled
}
