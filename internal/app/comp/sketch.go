package comp

import (
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/font"
	"github.com/zrcoder/ndor/internal/sketch"
)

// SketchOn follows the sketch setting: a view that reads it is drawn again when it changes.
var SketchOn = ui.NewSignal(false)

// SketchTheme returns base with the sketch font when the sketch style is on.
func SketchTheme(base *ui.Theme) *ui.Theme {
	if !SketchOn.Peek() {
		return base
	}
	t := *base
	t.Font = font.Sketch()
	return &t
}

// applySketch turns the sketch style on or off, and tells the UI to be drawn again.
func applySketch(on bool) {
	sketch.Set(on)
	SketchOn.Set(on)
}
