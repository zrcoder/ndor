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
	attr := fmt.Sprintf(`fill="%s" stroke="%s" stroke-width="%s"`, l.Fill.Hex(), l.Stroke.Hex(), fnum(l.StrokeWidth))
	if l.Fill.A < 255 {
		attr += fmt.Sprintf(` fill-opacity="%s"`, fnum(float32(l.Fill.A)/255))
	}
	if l.Stroke.A < 255 {
		attr += fmt.Sprintf(` stroke-opacity="%s"`, fnum(float32(l.Stroke.A)/255))
	}

	switch n.Kind() {
	case "diamond":
		cx, cy := n.X+n.W/2, n.Y+n.H/2
		fmt.Fprintf(b, `<polygon points="%s,%s %s,%s %s,%s %s,%s" %s/>`,
			fnum(cx), fnum(n.Y), fnum(n.X+n.W), fnum(cy),
			fnum(cx), fnum(n.Y+n.H), fnum(n.X), fnum(cy), attr)
	case "circle", "oval":
		fmt.Fprintf(b, `<ellipse cx="%s" cy="%s" rx="%s" ry="%s" %s/>`,
			fnum(n.X+n.W/2), fnum(n.Y+n.H/2), fnum(n.W/2), fnum(n.H/2), attr)
	case "hexagon":
		cy := n.Y + n.H/2
		inset := n.W * 0.22
		fmt.Fprintf(b, `<polygon points="%s,%s %s,%s %s,%s %s,%s %s,%s %s,%s" %s/>`,
			fnum(n.X+inset), fnum(n.Y), fnum(n.X+n.W-inset), fnum(n.Y),
			fnum(n.X+n.W), fnum(cy), fnum(n.X+n.W-inset), fnum(n.Y+n.H),
			fnum(n.X+inset), fnum(n.Y+n.H), fnum(n.X), fnum(cy), attr)
	default:
		fmt.Fprintf(b, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s" %s/>`,
			fnum(n.X), fnum(n.Y), fnum(n.W), fnum(n.H), fnum(l.Radius), attr)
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
	cx := n.X + n.W/2
	cy := n.Y + n.H/2
	for i, line := range n.Lines {
		y := cy + (float32(i)-(float32(len(n.Lines))-1)/2)*LineHeight
		fmt.Fprintf(b, `<text x="%s" y="%s" %s>%s</text>`, fnum(cx), fnum(y), font, html.EscapeString(line))
	}
}

func (e *Edge) writeSVG(b *strings.Builder) {
	class := ""
	if e.Animated {
		class = ` class="flow-animated"`
	}
	fmt.Fprintf(b, `<path d="M %s %s C %s %s %s %s %s %s" fill="none" stroke="%s" stroke-width="2" stroke-linecap="round"%s/>`,
		fnum(e.Start.X), fnum(e.Start.Y),
		fnum(e.C1.X), fnum(e.C1.Y), fnum(e.C2.X), fnum(e.C2.Y), fnum(e.End.X), fnum(e.End.Y),
		edgeColor, class)

	tip, baseL, baseR := e.Arrow()
	fmt.Fprintf(b, `<polygon points="%s,%s %s,%s %s,%s" fill="%s"/>`,
		fnum(tip.X), fnum(tip.Y), fnum(baseL.X), fnum(baseL.Y), fnum(baseR.X), fnum(baseR.Y), edgeColor)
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

// Arrow returns the tip and base corners of the arrowhead at the edge's end.
func (e *Edge) Arrow() (tip, left, right Point) {
	dir := tangent(e.Start, e.C1, e.C2, e.End, 1)
	perp := Point{-dir.Y, dir.X}
	tip = e.End
	base := Point{e.End.X - dir.X*arrowSize, e.End.Y - dir.Y*arrowSize}
	left = Point{base.X + perp.X*arrowSize/2, base.Y + perp.Y*arrowSize/2}
	right = Point{base.X - perp.X*arrowSize/2, base.Y - perp.Y*arrowSize/2}
	return
}

func fnum(v float32) string {
	return strconv.FormatFloat(float64(v), 'f', -1, 32)
}
