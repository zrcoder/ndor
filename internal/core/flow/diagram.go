package flow

import (
	"github.com/egoist/mygo/ui"
	"github.com/firede/limu/limumygo"
	"github.com/firede/limu/scene"
	"github.com/firede/limu/style"
	limusvg "github.com/firede/limu/svg"
)

// Diagram is a laid out flow.
type Diagram struct {
	Scene *scene.Scene
}

// SVG returns the diagram as a standalone SVG document.
func (d *Diagram) SVG() []byte {
	if d == nil || d.Scene == nil {
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	}
	return []byte(limusvg.Render(d.Scene, &limusvg.Options{Look: style.Look{Theme: style.Kohu()}}))
}

func (d *Diagram) View() ui.Element {
	if d == nil || d.Scene == nil {
		return ui.Box()
	}
	return limumygo.View(d.Scene, &limumygo.Options{Look: style.Look{Theme: style.Kohu()}}).Element()
}
