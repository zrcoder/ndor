package flow

import (
	"github.com/egoist/mygo/ui"
	"github.com/firede/limu/limumygo"
)

// View renders the diagram as a UI element.
func (d *Diagram) View() ui.Element {
	if d == nil || d.Scene == nil {
		return ui.Box()
	}
	return limumygo.View(d.Scene, &limumygo.Options{Fonts: limumygo.DefaultFonts}).Element()
}
