// Package sketch says whether the app draws in its sketch style, and makes the ink of its
// sketch strokes.
package sketch

import (
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"

	rough "github.com/d2lang/rough-go"
	"github.com/egoist/mygo/ui"
)

// The ink of a sketch stroke, as rough draws it: how far it strays from the path, in DIPs,
// how rough it is, and how far it bows between its ends. Markers are small, so their ink
// strays less than a line's, and is drawn once.
const (
	Roughness = 1.1
	Bowing    = 1
	Random    = 1.6
	MarkScale = 0.5
)

// on is true when the app draws in its sketch style.
var on atomic.Bool

// On reports whether the app draws in its sketch style.
func On() bool { return on.Load() }

// Set turns the sketch style on or off.
func Set(v bool) { on.Store(v) }

// Gen makes the ink of the strokes. A generator keeps no state between strokes that a seed
// does not fix, so one serves the whole app.
var Gen = rough.NewGenerator(nil)

// Options is how rough draws the ink of one stroke: scale times as far from its path as a
// line of the ink strays, and the same wherever the stroke is drawn, as the seed fixes it.
func Options(scale float32, seed uint32) *rough.Options {
	return &rough.Options{
		Roughness:           new(Roughness),
		Bowing:              rough.Float64(Bowing),
		MaxRandomnessOffset: new(Random * float64(scale)),
		Seed:                new(float64(seed)),
	}
}

// MarkOptions is how rough draws the ink of a marker: with the seed alone, as a marker's
// sides are short and a bow would curl them, and in one stroke.
func MarkOptions(seed uint32) *rough.Options {
	return &rough.Options{
		Roughness:           new(Roughness),
		Bowing:              rough.Float64(0),
		MaxRandomnessOffset: new(Random * MarkScale),
		Seed:                new(float64(seed)),
		DisableMultiStroke:  new(true),
	}
}

// FillOptions is how rough fills a shape in the sketch style: the same ink, filled solid.
func FillOptions(seed uint32) *rough.Options {
	o := Options(1, seed)
	o.FillStyle = new("solid")
	// Rough draws a fill only when a fill is asked for; the color it is given is the color
	// of the drawing's own fill.
	o.Fill = new("#000")
	return o
}

// Add adds the strokes of a drawing of rough to a path, each point moved by pt, or as it is
// when pt is nil.
func Add(path *ui.Path, d rough.Drawable, pt func(x, y float32) (float32, float32)) {
	addSets(path, d, rough.OpSetPath, pt)
}

// AddFill adds the fills of a drawing of rough to a path: the outline rough fills, not the
// strokes over it, which would fill nothing on their own.
func AddFill(path *ui.Path, d rough.Drawable, pt func(x, y float32) (float32, float32)) {
	addSets(path, d, rough.OpSetFillPath, pt)
}

// StrokeData is a drawing of rough as SVG path data of its strokes.
func StrokeData(d rough.Drawable) string { return roundPathData(setsToPath(d, rough.OpSetPath)) }

// FillData is a drawing of rough as SVG path data of its fills.
func FillData(d rough.Drawable) string { return roundPathData(setsToPath(d, rough.OpSetFillPath)) }

var numberToken = regexp.MustCompile(`-?\d+\.?\d*(?:[eE][-+]?\d+)?`)

// addSets adds the sets of a type of a drawing of rough to a path.
func addSets(path *ui.Path, d rough.Drawable, typ rough.OpSetType, pt func(x, y float32) (float32, float32)) {
	for _, set := range d.Sets {
		if set.Type != typ {
			continue
		}
		for _, op := range set.Ops {
			addOp(path, op, pt)
		}
	}
}

// addOp adds an operation of rough to a path, its points moved by pt, or as they are when pt
// is nil.
func addOp(path *ui.Path, op rough.Op, pt func(x, y float32) (float32, float32)) {
	d := op.Data
	at := func(i int) (float32, float32) {
		x, y := float32(d[i]), float32(d[i+1])
		if pt == nil {
			return x, y
		}
		return pt(x, y)
	}
	switch {
	case op.Op == rough.OpMove && len(d) >= 2:
		path.MoveTo(at(0))
	case op.Op == rough.OpLineTo && len(d) >= 2:
		path.LineTo(at(0))
	case op.Op == rough.OpBCurveTo && len(d) >= 6:
		c1x, c1y := at(0)
		c2x, c2y := at(2)
		x, y := at(4)
		path.CubeTo(c1x, c1y, c2x, c2y, x, y)
	case op.Op == rough.OpQCurveTo && len(d) >= 4:
		cx, cy := at(0)
		x, y := at(2)
		path.QuadTo(cx, cy, x, y)
	}
}

// roundPathData keeps each coordinate in a rough path to two decimals, trimming
// trailing zeros, so exported SVGs stay small without changing the drawn shape.
func roundPathData(s string) string {
	return numberToken.ReplaceAllStringFunc(s, func(tok string) string {
		v, err := strconv.ParseFloat(tok, 64)
		if err != nil {
			return tok
		}
		if v > -0.005 && v < 0.005 {
			return "0"
		}
		r := strconv.FormatFloat(v, 'f', 2, 64)
		r = strings.TrimRight(r, "0")
		r = strings.TrimRight(r, ".")
		if r == "-0" {
			return "0"
		}
		return r
	})
}

// setsToPath is the sets of a type of a drawing of rough as SVG path data.
func setsToPath(d rough.Drawable, typ rough.OpSetType) string {
	var b strings.Builder
	for _, set := range d.Sets {
		if set.Type != typ {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(Gen.OpsToPath(set))
	}
	return b.String()
}
