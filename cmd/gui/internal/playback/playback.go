// Package playback holds the timing and step sounds shared by animated turtle views.
package playback

import (
	"math/rand/v2"
	"time"

	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
)

const (
	StepDelay      = 30 * time.Millisecond
	gopherFrameDur = 65 * time.Millisecond
	stepSoundEvery = 10
)

// stepNotes spans three octaves of the C major pentatonic, so random picks
// still sound consonant.
var stepNotes = [15]float64{
	261.63, 293.66, 329.63, 392.00, 440.00,
	523.25, 587.33, 659.25, 783.99, 880.00,
	1046.50, 1174.66, 1318.51, 1567.98, 1760.00,
}

// Frame returns the sprite frame to draw, never a negative index.
func Frame(now, start time.Time, count int) int {
	if count <= 0 {
		return 0
	}
	return max(0, int(now.Sub(start)/gopherFrameDur)) % count
}

// TickSound plays a note every few steps so dense moves do not turn into a buzz.
func TickSound(steps int) {
	if steps > 0 && steps%stepSoundEvery == 0 {
		sound.PlayNote(stepNotes[rand.IntN(len(stepNotes))])
	}
}
