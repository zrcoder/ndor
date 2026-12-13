package flow

import (
	"fmt"
	"html"
	"strconv"
	"strings"
)

const (
	edgeColor = "#6b7280"
	arrowSize = 10
)

// SVG returns the diagram as a standalone SVG document.
func (d *Diagram) SVG() []byte {
	var b strings.Builder
	const pad = 16
	w, h := d.W+2*pad, d.H+2*pad
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?>`)
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s">`,
		fnum(w), fnum(h), fnum(w), fnum(h))
	b.WriteString(`<style>
text{font-family:-apple-system,"Segoe UI",sans-serif}
.flow-animated{stroke-dasharray:8 6;animation:flowdash .6s linear infinite}
@keyframes flowdash{to{stroke-dashoffset:-14}}
@media (prefers-reduced-motion:reduce){.flow-animated{animation:none}}
</style>`)
	b.WriteString(`<g transform="translate(` + fnum(pad) + `,` + fnum(pad) + `)">`)

	for _, e := range d.Edges {
		e.writeSVG(&b)
	}
	for _, n := range d.Nodes {
		n.writeSVG(&b)
	}
	for _, e := range d.Edges {
		e.writeSVGLabel(&b)
	}

	b.WriteString(`</g></svg>`)
	return []byte(b.String())
}

func (n *Node) writeSVG(b *strings.Builder) {
	l := n.Look()
	stroke := fmt.Sprintf(`stroke="%s" stroke-width="%s"`, l.Stroke.Hex(), fnum(l.StrokeWidth))
	if l.Stroke.A < 255 {
		stroke += fmt.Sprintf(` stroke-opacity="%s"`, fnum(float32(l.Stroke.A)/255))
	}
	fill := fmt.Sprintf(`fill="%s"`, l.Fill.Hex())
	if l.Fill.A < 255 {
		fill += fmt.Sprintf(` fill-opacity="%s"`, fnum(float32(l.Fill.A)/255))
	}
	for _, sp := range n.Paths() {
		f := fill
		if sp.StrokeOnly {
			f = `fill="none"`
		}
		fmt.Fprintf(b, `<path d="%s" %s %s/>`, sp.d(), f, stroke)
	}

	font := fmt.Sprintf(`font-size="%s" fill="%s" text-anchor="middle" dominant-baseline="central"`,
		fnum(FontSize), l.Font.Hex())
	if l.Font.A < 255 {
		font += fmt.Sprintf(` fill-opacity="%s"`, fnum(float32(l.Font.A)/255))
	}
	if l.Bold {
		font += ` font-weight="bold"`
	}
	if l.Italic {
		font += ` font-style="italic"`
	}
	c := n.LabelCenter()
	for i, line := range n.Lines {
		y := c.Y + (float32(i)-(float32(len(n.Lines))-1)/2)*LineHeight
		fmt.Fprintf(b, `<text x="%s" y="%s" %s>%s</text>`, fnum(c.X), fnum(y), font, html.EscapeString(line))
	}
}

// d renders the path in SVG syntax.
func (sp ShapePath) d() string {
	var b strings.Builder
	for _, c := range sp.Commands {
		switch c.Op {
		case 'M':
			fmt.Fprintf(&b, `M %s %s `, fnum(c.Args[0]), fnum(c.Args[1]))
		case 'L':
			fmt.Fprintf(&b, `L %s %s `, fnum(c.Args[0]), fnum(c.Args[1]))
		case 'C':
			fmt.Fprintf(&b, `C %s %s %s %s %s %s `,
				fnum(c.Args[0]), fnum(c.Args[1]), fnum(c.Args[2]),
				fnum(c.Args[3]), fnum(c.Args[4]), fnum(c.Args[5]))
		case 'Z':
			b.WriteString("Z")
		}
	}
	return strings.TrimSpace(b.String())
}

func (e *Edge) writeSVG(b *strings.Builder) {
	class := ""
	if e.Animated {
		class = ` class="flow-animated"`
	}
	h := e.Head()
	fmt.Fprintf(b, `<path d="M %s %s C %s %s %s %s %s %s" fill="none" stroke="%s" stroke-width="2" stroke-linecap="round"%s/>`,
		fnum(h.Tail[0].X), fnum(h.Tail[0].Y),
		fnum(h.Tail[1].X), fnum(h.Tail[1].Y), fnum(h.Tail[2].X), fnum(h.Tail[2].Y), fnum(h.Tail[3].X), fnum(h.Tail[3].Y),
		edgeColor, class)

	fmt.Fprintf(b, `<polygon points="%s,%s %s,%s %s,%s" fill="%s"/>`,
		fnum(h.Tip.X), fnum(h.Tip.Y), fnum(h.Left.X), fnum(h.Left.Y), fnum(h.Right.X), fnum(h.Right.Y), edgeColor)
}

func (e *Edge) writeSVGLabel(b *strings.Builder) {
	if e.Label == "" {
		return
	}
	w := textWidth(e.Label) + 10
	h := float32(18)
	x, y := e.LabelAt.X-w/2, e.LabelAt.Y-h/2
	fmt.Fprintf(b, `<rect x="%s" y="%s" width="%s" height="%s" rx="3" fill="#ffffff" fill-opacity="0.92"/>`,
		fnum(x), fnum(y), fnum(w), fnum(h))
	fmt.Fprintf(b, `<text x="%s" y="%s" font-size="%s" fill="#374151" text-anchor="middle" dominant-baseline="central">%s</text>`,
		fnum(e.LabelAt.X), fnum(e.LabelAt.Y), fnum(LabelSize), html.EscapeString(e.Label))
}

func fnum(v float32) string {
	return strconv.FormatFloat(float64(v), 'f', -1, 32)
}
