// Package flow describes diagrams built by XGo code.
package flow

import (
	"math"
	"sort"
	"strings"
)

// Point is a point in diagram coordinates.
type Point struct{ X, Y float32 }

// Node is one node of a diagram.
type Node struct {
	Label string
	Shape string
	Style map[string]any

	// Layout set by Build.
	X, Y, W, H float32
	Lines      []string
}

// Edge connects two nodes.
type Edge struct {
	from, to *Node
	Label    string
	Animated bool

	// Layout set by Build.
	Start, C1, C2, End Point
	LabelAt            Point
	fromFrac, toFrac   float32 // where the edge meets each node border, 0..1
}

// SetShape sets the node's shape and returns the node, for chaining.
func (n *Node) SetShape(shape string) *Node {
	n.Shape = shape
	return n
}

// SetStyle sets the node's style and returns the node, for chaining.
func (n *Node) SetStyle(style map[string]any) *Node {
	n.Style = style
	return n
}

// SetAnimated sets whether the edge animates and returns the edge.
func (e *Edge) SetAnimated(animated bool) *Edge {
	e.Animated = animated
	return e
}

// direction is the overall layout direction; down is the default.
type direction uint8

const (
	dirDown direction = iota
	dirUp
	dirLeft
	dirRight
)

// Context collects the nodes and edges of one run.
type Context struct {
	nodes []*Node
	edges []*Edge
	dir   direction
}

// Direction sets the overall layout direction: down (default), up, left or
// right. Unknown values fall back to down.
func (c *Context) Direction(name string) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "up":
		c.dir = dirUp
	case "left":
		c.dir = dirLeft
	case "right":
		c.dir = dirRight
	default:
		c.dir = dirDown
	}
}

// Global is the context of the code being run.
var Global = &Context{}

// Reset clears Global for a new run.
func Reset() { Global = &Context{} }

// NewNode adds a node labeled label and returns it.
func (c *Context) NewNode(label string) *Node {
	n := &Node{Label: label, Style: map[string]any{}}
	c.nodes = append(c.nodes, n)
	return n
}

// Connect adds an edge from a to b, labeled label.
func (c *Context) Connect(a, b *Node, label string) *Edge {
	if a == nil || b == nil {
		return nil
	}
	e := &Edge{from: a, to: b, Label: label}
	c.edges = append(c.edges, e)
	return e
}

// Diagram is a laid out flow.
type Diagram struct {
	Nodes    []*Node
	Edges    []*Edge
	W, H     float32
	Animated bool
	dir      direction
}

const (
	FontSize   = float32(14)
	LineHeight = float32(18)
	LabelSize  = float32(12)
	padX       = float32(18)
	padY       = float32(12)
	gapX       = float32(56)
	gapY       = float32(72)
)

// Build measures, ranks and routes the current diagram.
func Build(c *Context) *Diagram {
	d := &Diagram{Nodes: c.nodes, Edges: c.edges, dir: c.dir}
	for _, n := range d.Nodes {
		n.measure()
	}
	d.layout(c.dir)
	d.routeEdges()
	return d
}

// measure sets a node's size from its label and shape.
func (n *Node) measure() {
	lines := strings.Split(n.Label, "\n")
	n.Lines = lines

	maxW := float32(0)
	for _, line := range lines {
		maxW = max(maxW, textWidth(line))
	}
	h := float32(len(lines))*LineHeight + 2*padY
	w := maxW + 2*padX

	switch n.Kind() {
	case "diamond":
		w = max(w, h*1.2) * 1.3
		h *= 1.3
	case "circle":
		w = max(w, h)
		h = w
	case "oval":
		// grow text extents by sqrt(2) so the label box fits inside the ellipse
		w = maxW*1.42 + 2*padX
		h = float32(len(lines))*LineHeight*1.42 + 2*padY
	case "hexagon":
		w += h * 0.4
	case "square":
		w = max(w, h)
		h = w
	case "parallelogram":
		w += 44
	case "step":
		w += 60
	case "queue":
		w += 48
	case "cylinder":
		w += 8
		h = max(h+40, float32(len(lines))*LineHeight+72)
	case "stored_data":
		w += 8
	case "person":
		w = max(w, 56)
		h = max(h, 72)
	case "cloud":
		w += 24
		h += 18
	case "callout":
		h = max(h+16, float32(len(lines))*LineHeight+45, 64)
	case "document", "page":
		h += 10
	case "package":
		h += 12
	}
	n.W, n.H = max(w, 60), max(h, 48)
}

// textWidth estimates a label's width without a font: wide runes (CJK)
// count a full em, others a little over half.
func textWidth(s string) float32 {
	w := float32(0)
	for _, r := range s {
		switch {
		case r >= 0x2e80:
			w += 14
		case r == ' ':
			w += 4
		default:
			w += 8
		}
	}
	return w
}

// layout ranks nodes by their longest path and places each rank in a row.
func (d *Diagram) layout(dir direction) {
	n := len(d.Nodes)
	if n == 0 {
		return
	}
	index := make(map[*Node]int, n)
	for i, node := range d.Nodes {
		index[node] = i
	}

	rank := make([]int, n)
	indeg := make([]int, n)
	out := make([][]int, n)
	for _, e := range d.Edges {
		if e.from == e.to {
			continue
		}
		from, to := index[e.from], index[e.to]
		indeg[to]++
		out[from] = append(out[from], to)
	}

	queue := make([]int, 0, n)
	for i, deg := range indeg {
		if deg == 0 {
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		for _, j := range out[i] {
			rank[j] = max(rank[j], rank[i]+1)
			indeg[j]--
			if indeg[j] == 0 {
				queue = append(queue, j)
			}
		}
	}
	// Cycles: put each remaining node after its processed predecessors.
	next := 0
	for _, r := range rank {
		next = max(next, r+1)
	}
	for i, deg := range indeg {
		if deg > 0 {
			rank[i] = max(rank[i], next)
			next++
		}
	}

	maxRank := 0
	for _, r := range rank {
		maxRank = max(maxRank, r)
	}
	rows := make([][]*Node, maxRank+1)
	for i, r := range rank {
		rows[r] = append(rows[r], d.Nodes[i])
	}

	horizontal := dir == dirLeft || dir == dirRight
	alongGap, crossGap := gapY, gapX
	if horizontal {
		alongGap, crossGap = gapX, gapY
	}
	// thick is a rank's size along the flow, wide its size across it.
	thick := make([]float32, len(rows))
	wide := make([]float32, len(rows))
	crossTotal := float32(0)
	for r, row := range rows {
		wide[r] = float32(len(row)-1) * crossGap
		for _, node := range row {
			if horizontal {
				thick[r] = max(thick[r], node.W)
				wide[r] += node.H
			} else {
				thick[r] = max(thick[r], node.H)
				wide[r] += node.W
			}
		}
		crossTotal = max(crossTotal, wide[r])
	}
	alongTotal := float32(len(rows)-1) * alongGap
	for _, t := range thick {
		alongTotal += t
	}
	if horizontal {
		d.W, d.H = alongTotal, crossTotal
	} else {
		d.W, d.H = crossTotal, alongTotal
	}

	pos := float32(0)
	for r, row := range rows {
		c := (crossTotal - wide[r]) / 2
		for _, node := range row {
			if horizontal {
				node.X = pos + (thick[r]-node.W)/2
				node.Y = c
				c += node.H + crossGap
			} else {
				node.X = c
				node.Y = pos + (thick[r]-node.H)/2
				c += node.W + crossGap
			}
		}
		pos += thick[r] + alongGap
	}

	// up and left are the same layout mirrored, so ranks flow backwards.
	switch dir {
	case dirUp:
		for _, n := range d.Nodes {
			n.Y = d.H - n.Y - n.H
		}
	case dirLeft:
		for _, n := range d.Nodes {
			n.X = d.W - n.X - n.W
		}
	}
}

// side is a node border that edges attach to.
type side uint8

const (
	sideTop side = iota
	sideBottom
	sideLeft
	sideRight
)

// sideOf picks the facing borders for an edge.
func (e *Edge) sideOf(dir direction) (from, to side) {
	a, b := e.from, e.to
	acy, bcy := a.Y+a.H/2, b.Y+b.H/2
	acx, bcx := a.X+a.W/2, b.X+b.W/2
	if dir == dirLeft || dir == dirRight {
		if bcx > acx {
			return sideRight, sideLeft
		}
		if acx > bcx {
			return sideLeft, sideRight
		}
		if bcy >= acy {
			return sideBottom, sideTop
		}
		return sideTop, sideBottom
	}
	switch {
	case bcy-acy >= (a.H+b.H)/2 && bcy > acy:
		return sideBottom, sideTop
	case acy-bcy >= (a.H+b.H)/2:
		return sideTop, sideBottom
	case bcx > acx:
		return sideRight, sideLeft
	default:
		return sideLeft, sideRight
	}
}

// sidePoint is the point at fraction f along a node border.
func sidePoint(n *Node, s side, f float32) Point {
	switch s {
	case sideTop:
		if n.Kind() == "package" {
			// attachSpan only offers the body top below the tab
			_, th := packageTop(n.W, n.H)
			return Point{n.X + n.W*f, n.Y + th}
		}
		return Point{n.X + n.W*f, n.Y}
	case sideBottom:
		if n.Kind() == "document" {
			// the wavy bottom meets the box sides twelve pixels above the box
			return Point{n.X + n.W*f, n.Y + n.H - 12}
		}
		return Point{n.X + n.W*f, n.Y + n.H}
	case sideLeft:
		switch n.Kind() {
		case "parallelogram":
			ww := min(float32(26), n.W/2)
			return Point{n.X + ww/2, n.Y + n.H/2}
		case "step":
			return Point{n.X + min(float32(35), n.W/2), n.Y + n.H/2}
		}
		return Point{n.X, n.Y + n.H*f}
	default:
		switch n.Kind() {
		case "stored_data":
			ww := min(float32(15), n.W/2)
			return Point{n.X + n.W - ww, n.Y + n.H/2}
		case "parallelogram":
			ww := min(float32(26), n.W/2)
			return Point{n.X + n.W - ww/2, n.Y + n.H/2}
		}
		return Point{n.X + n.W, n.Y + n.H*f}
	}
}

// routeEdges spreads the edges meeting a border over it, then routes each one.
// A single edge still attaches at the border's center.
func (d *Diagram) routeEdges() {
	type end struct {
		e     *Edge
		start bool
		side  side
	}
	ends := make(map[*Node][]end, len(d.Nodes))
	for _, e := range d.Edges {
		fs, ts := e.sideOf(d.dir)
		ends[e.from] = append(ends[e.from], end{e, true, fs})
		ends[e.to] = append(ends[e.to], end{e, false, ts})
	}
	for node, list := range ends {
		// order attachments along each border by the other end's position, so
		// edges fan out in target order and cross less
		key := func(en end) float32 {
			o := en.e.to
			if !en.start {
				o = en.e.from
			}
			if en.side == sideTop || en.side == sideBottom {
				return o.X + o.W/2
			}
			return o.Y + o.H/2
		}
		sort.Slice(list, func(i, j int) bool {
			if list[i].side != list[j].side {
				return list[i].side < list[j].side
			}
			return key(list[i]) < key(list[j])
		})
		var counts [4]int
		for _, en := range list {
			counts[en.side]++
		}
		var seen [4]int
		for _, en := range list {
			seen[en.side]++
			lo, hi := node.attachSpan(en.side)
			f := (lo + hi) / 2
			if lo != hi {
				f = lo + (hi-lo)*float32(seen[en.side])/float32(counts[en.side]+1)
			}
			if en.start {
				en.e.fromFrac = f
			} else {
				en.e.toFrac = f
			}
		}
	}
	for _, e := range d.Edges {
		e.route(d.dir)
		d.Animated = d.Animated || e.Animated
	}
}

// route sets an edge's cubic from the borders picked by sideOf.
func (e *Edge) route(dir direction) {
	fs, ts := e.sideOf(dir)
	e.Start = sidePoint(e.from, fs, e.fromFrac)
	e.End = sidePoint(e.to, ts, e.toFrac)
	if fs == sideTop || fs == sideBottom {
		dy := e.End.Y - e.Start.Y
		e.C1 = Point{e.Start.X, e.Start.Y + dy*0.45}
		e.C2 = Point{e.End.X, e.End.Y - dy*0.45}
	} else {
		dx := e.End.X - e.Start.X
		e.C1 = Point{e.Start.X + dx*0.45, e.Start.Y}
		e.C2 = Point{e.End.X - dx*0.45, e.End.Y}
	}
	e.LabelAt = cubicPoint(e.Start, e.C1, e.C2, e.End, 0.5)
}

func cubicPoint(p0, p1, p2, p3 Point, t float32) Point {
	u := 1 - t
	a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
	return Point{
		X: a*p0.X + b*p1.X + c*p2.X + d*p3.X,
		Y: a*p0.Y + b*p1.Y + c*p2.Y + d*p3.Y,
	}
}

// Head is an arrowhead plus the curve that stops at its base, so the stroke
// and the arrow meet without a gap or an overshoot past the tip.
type Head struct {
	Tail             [4]Point // cubic from Start to the arrow base
	Tip, Left, Right Point
}

// Head builds the arrowhead from the last arrowSize of the curve, following
// the path instead of the end tangent, as d2/mygoflow do.
func (e *Edge) Head() Head {
	base := splitCubic(e.Start, e.C1, e.C2, e.End, e.baseT())
	dir := unit(Point{e.End.X - base[3].X, e.End.Y - base[3].Y})
	perp := Point{-dir.Y, dir.X}
	half := float32(arrowSize) / 2
	return Head{
		Tail:  base,
		Tip:   e.End,
		Left:  Point{base[3].X + perp.X*half, base[3].Y + perp.Y*half},
		Right: Point{base[3].X - perp.X*half, base[3].Y - perp.Y*half},
	}
}

// baseT finds the curve parameter arrowSize away from the end.
func (e *Edge) baseT() float32 {
	const steps = 32
	prev, acc := e.End, float32(0)
	for i := steps - 1; i >= 0; i-- {
		t := float32(i) / steps
		cur := cubicPoint(e.Start, e.C1, e.C2, e.End, t)
		seg := float32(math.Hypot(float64(prev.X-cur.X), float64(prev.Y-cur.Y)))
		if seg > 0 && acc+seg >= arrowSize {
			return (float32(i+1) - (arrowSize-acc)/seg) / steps
		}
		acc += seg
		prev = cur
	}
	return 0
}

// splitCubic returns the [0,t] part of a cubic curve.
func splitCubic(p0, p1, p2, p3 Point, t float32) [4]Point {
	lerp := func(a, b Point) Point {
		return Point{a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t}
	}
	p01, p12, p23 := lerp(p0, p1), lerp(p1, p2), lerp(p2, p3)
	p012, p123 := lerp(p01, p12), lerp(p12, p23)
	return [4]Point{p0, p01, p012, lerp(p012, p123)}
}

// unit normalizes p; a zero vector falls back to pointing down.
func unit(p Point) Point {
	l := float32(math.Hypot(float64(p.X), float64(p.Y)))
	if l == 0 {
		return Point{0, 1}
	}
	return Point{p.X / l, p.Y / l}
}
