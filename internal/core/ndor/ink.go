package ndor

import (
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/internal/sketch"
)

// inkStroke strokes a recorded path in the sketch style, in the color and the width the stroke has when
// drawn as it is.
func inkStroke(p *ui.Painter, o strokeOp, tf renderXform) {
	path := new(ui.Path)
	path.Cap(ui.RoundCap).Join(ui.RoundJoin)
	sketch.Add(path, sketch.Gen.Path(o.path.d(), sketch.Options(1, o.seed)), tf.point)
	dashes := make([]float32, len(o.dashes))
	for i, d := range o.dashes {
		dashes[i] = d * tf.scale
	}
	path.Dash(0, dashes...)
	p.StrokePath(path, o.width*tf.scale, o.color)
}

// inkData is a recorded path as rough ink, in SVG path data.
func inkData(o strokeOp) string {
	return sketch.StrokeData(sketch.Gen.Path(o.path.d(), sketch.Options(1, o.seed)))
}

// inkSeed is the seed of the ink of an op: rough draws with a random stream of its own when
// its seed is 0, so the ops are numbered from 1. The same op draws the same ink wherever it
// is drawn.
func inkSeed(ops []drawOp) uint32 { return uint32(len(ops)) + 1 }
