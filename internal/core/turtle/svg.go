package turtle

import (
	"fmt"
	"strconv"
	"strings"
)

// SVG returns the trail as a standalone SVG document; the background is transparent.
func (p *Program) SVG() []byte {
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
	write := func(s seg) {
		if len(s.pts) < 2 {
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
	for _, s := range p.state.segments {
		write(s)
	}
	if len(p.state.cur) > 0 {
		write(seg{pts: p.state.cur, color: p.state.penColor, width: p.state.penWidth})
	}
	b.WriteString(`</svg>`)
	return []byte(b.String())
}

func num(v float32) string { return strconv.FormatFloat(float64(v), 'g', -1, 32) }
