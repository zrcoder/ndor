package turtle

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/zrcoder/ndor/internal/sketch"
)

// simplifyEps is the max distance (SVG px) at which a middle point is treated
// as lying on the chord of its neighbours. It only removes the per-frame
// subdivision points of straight steps; real corners stay well above it.
const simplifyEps = 0.02

// SVG returns the trail as a standalone SVG document; the background is transparent.
func (p *Program) SVG(sketchFlag ...bool) []byte {
	var minX, minY, maxX, maxY, maxWidth float32
	has := false
	add := func(q pt) {
		if !has {
			minX, maxX, minY, maxY = q.X, q.X, q.Y, q.Y
			has = true
			return
		}
		minX, maxX = min(minX, q.X), max(maxX, q.X)
		minY, maxY = min(minY, q.Y), max(maxY, q.Y)
	}
	for _, s := range p.state.segments {
		maxWidth = max(maxWidth, s.width)
		for _, q := range s.pts {
			add(q)
		}
	}
	for _, q := range p.state.cur {
		add(q)
	}
	maxWidth = max(maxWidth, p.state.penWidth)
	if !has {
		minX, minY, maxX, maxY = -1, -1, 1, 1
	}
	pad := max(4, maxWidth/2)
	x, y := minX-pad, -maxY-pad
	w, h := maxX-minX+2*pad, maxY-minY+2*pad

	items := make([]seg, 0, len(p.state.segments)+1)
	items = append(items, p.state.segments...)
	if len(p.state.cur) > 0 {
		items = append(items, seg{pts: p.state.cur, color: p.state.penColor, width: p.state.penWidth})
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="%s %s %s %s">`, num(w), num(h), num(x), num(y), num(w), num(h))
	sketchMode := len(sketchFlag) > 0 && sketchFlag[0]
	if sketchMode {
		for i, s := range items {
			writeSketch(&b, s, i)
		}
	} else {
		type rendered struct {
			pts   []pt
			class int
		}
		classes := map[styleKey]int{}
		var keys []styleKey
		runs := make([]rendered, 0, len(items))
		for _, s := range items {
			if len(s.pts) < 2 {
				continue
			}
			k := styleKey{s.color[0], s.color[1], s.color[2], s.color[3], s.width}
			ci, ok := classes[k]
			if !ok {
				ci = len(keys)
				classes[k] = ci
				keys = append(keys, k)
			}
			runs = append(runs, rendered{simplify(s.pts), ci})
		}
		b.WriteString(`<style>`)
		for i, k := range keys {
			fmt.Fprintf(&b, `.s%d{fill:none;stroke:#%02x%02x%02x;stroke-width:%s;stroke-linecap:round;stroke-linejoin:round`,
				i, k.r, k.g, k.b, num(k.w))
			if k.a != 255 {
				fmt.Fprintf(&b, `;stroke-opacity:%s`, num(float32(k.a)/255))
			}
			b.WriteString(`}`)
		}
		b.WriteString(`</style>`)
		for _, r := range runs {
			b.WriteString(`<polyline class="s`)
			b.WriteString(strconv.Itoa(r.class))
			b.WriteString(`" points="`)
			for i, q := range r.pts {
				if i > 0 {
					b.WriteByte(' ')
				}
				b.WriteString(coord(q.X))
				b.WriteByte(',')
				b.WriteString(coord(-q.Y))
			}
			b.WriteString(`"/>`)
		}
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}

type styleKey struct {
	r, g, b, a uint8
	w          float32
}

func writeSketch(b *strings.Builder, s seg, idx int) {
	if len(s.pts) < 2 {
		return
	}
	pts := simplify(s.pts)
	data := turtleRoughSVGPath(pts)
	opts := sketch.Options(1, turtleSegmentSeed(s, idx))
	d := sketch.Gen.Path(data, opts)
	roughData := sketch.StrokeData(d)
	fmt.Fprintf(b, `<path d="%s" fill="none" stroke="#%02x%02x%02x" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"`, roughData, s.color[0], s.color[1], s.color[2], num(s.width))
	if s.color[3] != 255 {
		fmt.Fprintf(b, ` stroke-opacity="%s"`, num(float32(s.color[3])/255))
	}
	b.WriteString(`/>`)
}

// simplify drops points that sit on the chord between their neighbours.
// addCmds splits every step into <=4px animation frames, which otherwise
// inflate straight strokes with dozens of collinear points in the SVG.
func simplify(pts []pt) []pt {
	n := len(pts)
	if n <= 2 {
		return pts
	}
	out := make([]pt, 0, n)
	out = append(out, pts[0])
	for i := 1; i < n-1; i++ {
		a, p, c := pts[i-1], pts[i], pts[i+1]
		drop := false
		dx, dy := float64(c.X-a.X), float64(c.Y-a.Y)
		if l := math.Hypot(dx, dy); l > 1e-6 {
			cross := math.Abs(float64(p.X-a.X)*dy - float64(p.Y-a.Y)*dx)
			// Only drop when p also lies between a and c. A forward-then-back
			// reversal puts the fold extremum outside the a-c segment (dot > 0);
			// deleting it would flatten the spike and lose the farthest point.
			between := float64(p.X-a.X)*float64(p.X-c.X)+float64(p.Y-a.Y)*float64(p.Y-c.Y) <= 0
			drop = between && cross/l <= simplifyEps
		}
		if !drop {
			out = append(out, p)
		}
	}
	return append(out, pts[n-1])
}

func turtleRoughSVGPath(pts []pt) string {
	var b strings.Builder
	for i, q := range pts {
		if i == 0 {
			fmt.Fprintf(&b, "M%s %s", coord(q.X), coord(-q.Y))
		} else {
			fmt.Fprintf(&b, " L%s %s", coord(q.X), coord(-q.Y))
		}
	}
	return b.String()
}

// coord formats a point coordinate with two decimals and never emits the
// scientific notation the SVG points grammar does not accept.
func coord(v float32) string {
	if v > -0.005 && v < 0.005 {
		return "0"
	}
	s := strconv.FormatFloat(float64(v), 'f', 2, 32)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}

func num(v float32) string {
	if v > -0.005 && v < 0.005 {
		return "0"
	}
	s := strconv.FormatFloat(float64(v), 'f', 2, 32)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}
