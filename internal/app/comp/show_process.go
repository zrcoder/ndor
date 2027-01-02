package comp

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// ShowProcess follows the "show process" setting: drawings and diagrams are
// drawn step by step instead of appearing at once.
var ShowProcess = ui.NewSignal(false)

// AnimateSteps returns how many of total steps to show at now for a playback
// started at start, and whether it is complete. Long drawings are capped so
// the playback stays short.
func AnimateSteps(total int, start *time.Time, now time.Time) (int, bool) {
	const (
		perStep = 40 * time.Millisecond
		minDur  = 600 * time.Millisecond
		maxDur  = 4 * time.Second
	)
	if start.IsZero() {
		*start = now
	}
	dur := time.Duration(total) * perStep
	dur = min(max(dur, minDur), maxDur)
	t := now.Sub(*start)
	if t >= dur {
		return total, true
	}
	if t < 0 {
		t = 0
	}
	n := max(int(int64(total)*int64(t)/int64(dur)), 1)
	return n, false
}

func applyShowProcess(on bool) { ShowProcess.Set(on) }
