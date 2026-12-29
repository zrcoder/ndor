package turtle

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/zrcoder/ndor/internal/sketch"
)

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

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="%s %s %s %s">`, num(w), num(h), num(x), num(y), num(w), num(h))
	sketchMode := len(sketchFlag) > 0 && sketchFlag[0]
	write := func(s seg, idx int) {
		if len(s.pts) < 2 {
			return
		}
		if sketchMode {
			data := turtleRoughSVGPath(s.pts)
			opts := sketch.Options(1, turtleSegmentSeed(s, idx))
			d := sketch.Gen.Path(data, opts)
			roughData := sketch.StrokeData(d)
			fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="#%02x%02x%02x" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"`, roughData, s.color[0], s.color[1], s.color[2], num(s.width))
			if s.color[3] != 255 {
				fmt.Fprintf(&b, ` stroke-opacity="%s"`, num(float32(s.color[3])/255))
			}
			b.WriteString(`/>`)
			return
		}
		b.WriteString(`<polyline points="`)
		for i, q := range s.pts {
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%s,%s", num(q.X), num(-q.Y))
		}
		fmt.Fprintf(&b, `" fill="none" stroke="#%02x%02x%02x" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"`, s.color[0], s.color[1], s.color[2], num(s.width))
		if s.color[3] != 255 {
			fmt.Fprintf(&b, ` stroke-opacity="%s"`, num(float32(s.color[3])/255))
		}
		b.WriteString(`/>`)
	}
	for i, s := range p.state.segments {
		write(s, i)
	}
	if len(p.state.cur) > 0 {
		write(seg{pts: p.state.cur, color: p.state.penColor, width: p.state.penWidth}, len(p.state.segments))
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}

func turtleRoughSVGPath(pts []pt) string {
	var b strings.Builder
	for i, q := range pts {
		if i == 0 {
			fmt.Fprintf(&b, "M%s %s", num(q.X), num(-q.Y))
		} else {
			fmt.Fprintf(&b, " L%s %s", num(q.X), num(-q.Y))
		}
	}
	return b.String()
}

func num(v float32) string { return strconv.FormatFloat(float64(v), 'g', -1, 32) }
