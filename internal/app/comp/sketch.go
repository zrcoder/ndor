package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/font"
	"github.com/zrcoder/ndor/internal/sketch"
)

// SketchOn follows the sketch setting: a view that reads it is drawn again when the setting
// changes, so that the whole UI takes the sketch font, or gives it up, with the drawings.
var SketchOn = ui.NewSignal(false)

// applySketch turns the sketch style on or off, and tells the UI to be drawn again.
func applySketch(on bool) {
	sketch.Set(on)
	SketchOn.Set(on)
}

// sketchAttrs adds the sketch font to the attributes of a root that is drawn outside the
// window's tree, as a dialog, a menu or a tooltip is: such a root inherits no text style, so
// it takes the font of its own.
func sketchAttrs(attrs ...s.Attr) []s.Attr {
	if !SketchOn.Peek() {
		return attrs
	}
	return append(attrs, s.Font(font.Sketch()))
}
