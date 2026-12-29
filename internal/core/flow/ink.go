package flow

import (
	"fmt"
	"math"
	"strings"

	rough "github.com/d2lang/rough-go"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/firede/limu/limumygo"
	"github.com/firede/limu/scene"
	"github.com/firede/limu/style"
	"github.com/zrcoder/ndor/internal/sketch"
)

// sketchDrawn draws an item as limumygo does, with its outlines inked as the sketch style inks them: the fills are
// limu's, and the strokes are rough paths over the parts' geometry. The pictures and the
// labels are drawn as they are, so that text stays sharp.
func sketchDrawn(p *limumygo.Painter, it *scene.Item, s style.Resolved, _ func()) {
	inkParts(p, it, s)
	inkEnds(p, it, s)
	p.Picture(it, s)
	p.Label(it, s)
}

// inkParts fills and strokes the parts of an item's outline: a box with the style's radius
// when it is Rounded, or a path, each painted as its Paint says.
func inkParts(p *limumygo.Painter, it *scene.Item, s style.Resolved) {
	for i, part := range it.Parts {
		fill, stroke := limumygo.Color(s.Fill, s.Opacity), limumygo.Color(s.Stroke, s.Opacity)
		switch part.Paint {
		case scene.StrokeOnly:
			fill = mygostyle.Color{}
		case scene.FillOnly:
			stroke = mygostyle.Color{}
		case scene.Solid:
			fill = limumygo.Color(s.Line, s.Opacity)
		case scene.Hollow:
			fill = limumygo.Color(s.Hollow, s.Opacity)
		case scene.Shade:
			stroke = mygostyle.Color{}
			fill = limumygo.Color(s.Shade, s.Opacity)
		case scene.Dot:
			stroke = mygostyle.Color{}
			fill = limumygo.Color(s.Marker, s.Opacity)
		}
		outline, radius := part.Path, 0.0
		if outline == nil {
			if part.Rounded {
				radius = max(s.Radius, 0)
			}
			outline = new(scene.Path).RoundRect(part.Box, radius)
		}
		if fill.A > 0 {
			if part.Path == nil {
				p.Fill(p.Rect(part.Box), fill, p.Len(radius))
			} else {
				p.FillPath(p.Path(outline), fill)
			}
		}
		if stroke.A > 0 && s.StrokeWidth > 0 {
			inkStroke(p, outline, s, inkSeed(it, i), stroke, 1)
		}
	}
}

// inkStroke strokes a part's outline in the sketch style in its color, scale times as far from the
// outline as a line of the ink strays.
func inkStroke(p *limumygo.Painter, path *scene.Path, s style.Resolved, seed uint32, c mygostyle.Color, scale float32) {
	w, dash := p.Len(s.StrokeWidth), inkDashes(p, s.Dash)
	p.StrokePath(inkDraw(p, path, sketch.Options(scale, seed), dash), w, c)
}

// inkDashes is a style's dashes in DIPs, or nil for a line drawn solid.
func inkDashes(p *limumygo.Painter, dash []float64) []float32 {
	if len(dash) == 0 {
		return nil
	}
	out := make([]float32, len(dash))
	total := 0.0
	for i, l := range dash {
		if !(l > 0) {
			return nil
		}
		out[i] = p.Len(l)
		total += l
	}
	if total <= 0 {
		return nil
	}
	return out
}

// inkEnds draws the markers at the ends of an edge in the sketch style, as its outline is drawn: a
// marker's filled parts are filled with rough outlines, and its strokes are inked.
func inkEnds(p *limumygo.Painter, it *scene.Item, s style.Resolved) {
	c, line := limumygo.Color(s.Marker, s.Opacity), limumygo.Color(s.Stroke, s.Opacity)
	if c.A == 0 && line.A == 0 {
		return
	}
	for i, m := range it.Ends {
		for _, part := range m.Outline() {
			outline := part.Path
			if outline == nil {
				outline = new(scene.Path).RoundRect(part.Box, 0)
			}
			ink := func() {
				if line.A > 0 && s.StrokeWidth > 0 {
					p.StrokePath(inkDraw(p, outline, sketch.MarkOptions(inkSeed(it, 1000+i)), nil), p.Len(s.StrokeWidth), line)
				}
			}
			switch part.Paint {
			case scene.FillOnly, scene.Solid:
				inkFill(p, outline, c)
				ink()
			case scene.StrokeOnly:
				ink()
			case scene.Hollow:
				inkFill(p, outline, limumygo.Color(s.Hollow, s.Opacity))
				ink()
			default:
				inkFill(p, outline, c)
				ink()
			}
		}
	}
}

// inkDraw is the path as rough strokes, in DIPs: an ellipse and a closed outline as rough
// draws them, and an open figure by the curve or the lines through its points.
func inkDraw(p *limumygo.Painter, path *scene.Path, opts *rough.Options, dash []float32) *ui.Path {
	out := new(ui.Path)
	out.Cap(ui.RoundCap).Join(ui.RoundJoin)
	if len(dash) > 0 {
		out.Dash(0, dash...)
	}
	if cx, cy, rx, ry, ok := inkEllipse(path); ok {
		x0, y0 := p.Point(scene.Point{X: cx - rx, Y: cy - ry})
		x1, y1 := p.Point(scene.Point{X: cx + rx, Y: cy + ry})
		sketch.Add(out, sketch.Gen.Ellipse(float64(x0+x1)/2, float64(y0+y1)/2, float64(x1-x0), float64(y1-y0), opts), nil)
		return out
	}
	sketch.Add(out, sketch.Gen.Path(inkPathData(p, path), opts), nil)
	return out
}

// inkEllipse is an outline as an ellipse when it is one, as Path.Ellipse draws one: one
// figure, closed, of four curves. Rough draws an ellipse as curves about points on it, but
// draws lines straight between points, so a circle sent to it as flattened points turns
// into a lumpy polygon. Its box is the box of the ellipse.
func inkEllipse(path *scene.Path) (cx, cy, rx, ry float64, ok bool) {
	if len(path.Ops) != 6 || path.Ops[0] != scene.MoveTo || path.Ops[5] != scene.Close {
		return 0, 0, 0, 0, false
	}
	for _, op := range path.Ops[1:5] {
		if op != scene.CubeTo {
			return 0, 0, 0, 0, false
		}
	}
	b := path.Bounds()
	if !(b.W > 0 && b.H > 0) {
		return 0, 0, 0, 0, false
	}
	return b.X + b.W/2, b.Y + b.H/2, b.W / 2, b.H / 2, true
}

// inkPathData is a path as SVG path data in DIPs, for rough to draw: rough draws each step
// of a path itself, as it draws the sides of its own shapes.
func inkPathData(p *limumygo.Painter, path *scene.Path) string {
	var b strings.Builder
	num := func(x, y float64) {
		bx, by := p.Point(scene.Point{X: x, Y: y})
		fmt.Fprintf(&b, " %.2f %.2f", bx, by)
	}
	path.Each(func(op scene.Op, a []float64) {
		switch op {
		case scene.MoveTo:
			b.WriteString("M")
			num(a[0], a[1])
		case scene.LineTo:
			b.WriteString("L")
			num(a[0], a[1])
		case scene.QuadTo:
			b.WriteString("Q")
			num(a[0], a[1])
			num(a[2], a[3])
		case scene.CubeTo:
			b.WriteString("C")
			num(a[0], a[1])
			num(a[2], a[3])
			num(a[4], a[5])
		case scene.Close:
			b.WriteString("Z")
		}
	})
	return b.String()
}

// inkSeed is the seed of an item's ink, and of the part at i: the same for the same item,
// wherever the scene is drawn.
func inkSeed(it *scene.Item, i int) uint32 {
	h := uint32(2166136261)
	for j := 0; j < len(it.Role); j++ {
		h = (h ^ uint32(it.Role[j])) * 16777619
	}
	x, y := int64(math.Round(it.At.X*8)), int64(math.Round(it.At.Y*8))
	seed := h ^ uint32(x)*2654435761 ^ uint32(y)*40503 ^ uint32(i)*2246822519
	// Rough draws from a random stream of its own when the seed is 0, so no item takes it:
	// the same item draws the same ink wherever it is drawn.
	if seed == 0 {
		return 1
	}
	return seed
}

// inkFill fills an outline of a marker as it is. Rough draws each side of a figure as a
// path of its own, which fills nothing, so the fill is the plain outline and the ink is the
// stroke over it.
func inkFill(p *limumygo.Painter, path *scene.Path, c mygostyle.Color) {
	p.FillPath(p.Path(path), c)
}
