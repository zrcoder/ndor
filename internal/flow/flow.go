// Package flow describes diagrams built by XGo code.
package flow

import (
	"math"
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

// Context collects the nodes and edges of one run.
type Context struct {
	nodes []*Node
	edges []*Edge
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
	d := &Diagram{Nodes: c.nodes, Edges: c.edges}
	for _, n := range d.Nodes {
		n.measure()
	}
	d.layout()
	for _, e := range d.Edges {
		e.route()
		d.Animated = d.Animated || e.Animated
	}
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
	case "circle", "oval":
		w = max(w, h)
		h = w
	case "hexagon":
		w += h * 0.4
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
func (d *Diagram) layout() {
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

	widths := make([]float32, len(rows))
	for r, row := range rows {
		widths[r] = float32(len(row)-1) * gapX
		for _, node := range row {
			widths[r] += node.W
		}
		d.W = max(d.W, widths[r])
	}

	y := float32(0)
	for r, row := range rows {
		rowH := float32(0)
		for _, node := range row {
			rowH = max(rowH, node.H)
		}
		x := (d.W - widths[r]) / 2
		for _, node := range row {
			node.X, node.Y = x, y+(rowH-node.H)/2
			x += node.W + gapX
		}
		y += rowH + gapY
	}
	d.H = max(y-gapY, 0)
}

// route sets an edge's cubic from the sides facing each other.
func (e *Edge) route() {
	a, b := e.from, e.to
	acx, acy := a.X+a.W/2, a.Y+a.H/2
	bcx, bcy := b.X+b.W/2, b.Y+b.H/2

	vertical := bcy-acy >= (a.H+b.H)/2 && bcy > acy
	backward := acy-bcy >= (a.H+b.H)/2
	switch {
	case vertical:
		e.Start = Point{acx, a.Y + a.H}
		e.End = Point{bcx, b.Y}
		dy := e.End.Y - e.Start.Y
		e.C1 = Point{e.Start.X, e.Start.Y + dy*0.45}
		e.C2 = Point{e.End.X, e.End.Y - dy*0.45}
	case backward:
		e.Start = Point{acx, a.Y}
		e.End = Point{bcx, b.Y + b.H}
		dy := e.End.Y - e.Start.Y
		e.C1 = Point{e.Start.X, e.Start.Y + dy*0.45}
		e.C2 = Point{e.End.X, e.End.Y - dy*0.45}
	case bcx > acx:
		e.Start = Point{a.X + a.W, acy}
		e.End = Point{b.X, bcy}
		dx := e.End.X - e.Start.X
		e.C1 = Point{e.Start.X + dx*0.45, e.Start.Y}
		e.C2 = Point{e.End.X - dx*0.45, e.End.Y}
	default:
		e.Start = Point{a.X, acy}
		e.End = Point{b.X + b.W, bcy}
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

// tangent returns the unit direction of a cubic at t.
func tangent(p0, p1, p2, p3 Point, t float32) Point {
	u := 1 - t
	dx := 3*u*u*(p1.X-p0.X) + 6*u*t*(p2.X-p1.X) + 3*t*t*(p3.X-p2.X)
	dy := 3*u*u*(p1.Y-p0.Y) + 6*u*t*(p2.Y-p1.Y) + 3*t*t*(p3.Y-p2.Y)
	l := float32(math.Hypot(float64(dx), float64(dy)))
	if l == 0 {
		return Point{0, 1}
	}
	return Point{dx / l, dy / l}
}
