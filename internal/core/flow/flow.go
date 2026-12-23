package flow

import (
	"fmt"
	"strings"

	"github.com/firede/limu"
	"github.com/firede/limu/diagram"
	"github.com/firede/limu/layout"
	"github.com/firede/limu/limumygo"
)

// Style holds reusable visual properties for nodes and edges.
// Node uses fill/stroke/strokeWidth/color; edge uses stroke/strokeWidth/opacity and arrow*.
type Style struct {
	fill, stroke, color string
	strokeWidth         *float32
	opacity             *float32
	arrowKind           string // "", "thick", "dotted"
	arrowHead           string // "", "arrow", "circle", "cross", "none"
	arrowTail           string // "", "arrow", "circle", "cross", "none"
}

func NewStyle() *Style { return &Style{} }

func (s *Style) Fill(v string) *Style         { s.fill = v; return s }
func (s *Style) Stroke(v string) *Style       { s.stroke = v; return s }
func (s *Style) Color(v string) *Style        { s.color = v; return s }
func (s *Style) StrokeWidth(v float32) *Style { s.strokeWidth = &v; return s }
func (s *Style) Opacity(v float32) *Style     { s.opacity = &v; return s }
func (s *Style) ArrowThick(v ...bool) *Style {
	if len(v) == 0 || v[0] {
		s.arrowKind = "thick"
	}
	return s
}
func (s *Style) ArrowDotted(v ...bool) *Style {
	if len(v) == 0 || v[0] {
		s.arrowKind = "dotted"
	}
	return s
}
func (s *Style) ArrowBi(v ...bool) *Style {
	if len(v) == 0 || v[0] {
		s.arrowTail = "arrow"
	}
	return s
}
func (s *Style) ArrowHead(v string) *Style { s.arrowHead = v; return s }
func (s *Style) ArrowTail(v string) *Style { s.arrowTail = v; return s }
func (s *Style) Copy() *Style {
	return &Style{
		fill:        s.fill,
		stroke:      s.stroke,
		color:       s.color,
		strokeWidth: s.strokeWidth,
		opacity:     s.opacity,
		arrowKind:   s.arrowKind,
		arrowHead:   s.arrowHead,
		arrowTail:   s.arrowTail,
	}
}

// Node is one node of a diagram.
type Node struct {
	Label    string
	shape    string
	icon     string
	style    Style
	children []*Node
	dir      *direction
}

// Edge connects two nodes.
type Edge struct {
	from, to *Node
	Label    string
	style    Style
}

// Shape sets the node's shape and returns the node, for chaining.
func (n *Node) Shape(shape string) *Node { n.shape = shape; return n }

// Icon sets the node's icon and returns the node, for chaining.
func (n *Node) Icon(icon string) *Node { n.icon = icon; return n }

// Style applies a reusable style to the node and returns the node.
func (n *Node) Style(s *Style) *Node {
	if s != nil {
		mergeNodeStyle(&n.style, s)
	}
	return n
}

func (n *Node) Fill(v string) *Node         { n.style.fill = v; return n }
func (n *Node) Stroke(v string) *Node       { n.style.stroke = v; return n }
func (n *Node) Color(v string) *Node        { n.style.color = v; return n }
func (n *Node) StrokeWidth(v float32) *Node { n.style.strokeWidth = &v; return n }

// Body makes the node a container and runs fn to build its children.
func (n *Node) Body(fn func()) *Node {
	if fn == nil {
		return n
	}
	old := Global.cur
	Global.cur = n
	fn()
	Global.cur = old
	return n
}

// Style applies a reusable style to the edge and returns the edge.
func (e *Edge) Style(s *Style) *Edge {
	if s != nil {
		mergeEdgeStyle(&e.style, s)
	}
	return e
}

func (e *Edge) Stroke(v string) *Edge       { e.style.stroke = v; return e }
func (e *Edge) StrokeWidth(v float32) *Edge { e.style.strokeWidth = &v; return e }
func (e *Edge) Opacity(v float32) *Edge     { e.style.opacity = &v; return e }

// Thick makes the edge thick.
func (e *Edge) Thick(v ...bool) *Edge { e.style.ArrowThick(v...); return e }

// Dotted makes the edge dotted.
func (e *Edge) Dotted(v ...bool) *Edge { e.style.ArrowDotted(v...); return e }

// Bi makes the edge bidirectional.
func (e *Edge) Bi(v ...bool) *Edge { e.style.ArrowBi(v...); return e }

// NoArrow removes markers from both ends.
func (e *Edge) NoArrow(v ...bool) *Edge {
	if len(v) == 0 || v[0] {
		e.style.arrowHead = "none"
		e.style.arrowTail = "none"
	}
	return e
}

// Head sets the target end marker: arrow, circle, cross, none.
func (e *Edge) Head(v string) *Edge { e.style.ArrowHead(v); return e }

// Tail sets the source end marker: arrow, circle, cross, none.
func (e *Edge) Tail(v string) *Edge { e.style.ArrowTail(v); return e }

func mergeNodeStyle(dst, src *Style) {
	if src.fill != "" {
		dst.fill = src.fill
	}
	if src.stroke != "" {
		dst.stroke = src.stroke
	}
	if src.color != "" {
		dst.color = src.color
	}
	if src.strokeWidth != nil {
		v := *src.strokeWidth
		dst.strokeWidth = &v
	}
}

func mergeEdgeStyle(dst, src *Style) {
	if src.stroke != "" {
		dst.stroke = src.stroke
	}
	if src.strokeWidth != nil {
		v := *src.strokeWidth
		dst.strokeWidth = &v
	}
	if src.opacity != nil {
		v := *src.opacity
		dst.opacity = &v
	}
	if src.arrowKind != "" {
		dst.arrowKind = src.arrowKind
	}
	if src.arrowHead != "" {
		dst.arrowHead = src.arrowHead
	}
	if src.arrowTail != "" {
		dst.arrowTail = src.arrowTail
	}
}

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
	cur   *Node
}

// Direction sets the overall layout direction: down (default), up, left or right.
// Inside a container body it sets that container's direction.
func (c *Context) Direction(name string) {
	d := dirDown
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "up":
		d = dirUp
	case "left":
		d = dirLeft
	case "right":
		d = dirRight
	}
	if c.cur != nil {
		c.cur.dir = &d
		return
	}
	c.dir = d
}

// Global is the context of the code being run.
var Global = &Context{}

// Reset clears Global for a new run.
func Reset() { Global = &Context{} }

// NewNode adds a node labeled label and returns it.
func (c *Context) NewNode(label string) *Node {
	n := &Node{Label: label}
	if c.cur != nil {
		c.cur.children = append(c.cur.children, n)
	} else {
		c.nodes = append(c.nodes, n)
	}
	return n
}

// Link adds an edge from a to b, labeled label.
func (c *Context) Link(a, b *Node, label string) *Edge {
	if a == nil || b == nil {
		return nil
	}
	e := &Edge{from: a, to: b, Label: label}
	c.edges = append(c.edges, e)
	return e
}

// Build measures, ranks and routes the current diagram.
func Build(c *Context) (*Diagram, error) {
	src := mermaid(c)
	d, err := limu.Parse(src, diagram.Options{})
	if err != nil {
		return nil, err
	}
	sc, err := d.Layout(&layout.Options{Measurer: limumygo.DefaultFonts})
	if err != nil {
		return nil, err
	}
	return &Diagram{Scene: sc}, nil
}

func mermaid(c *Context) string {
	var b strings.Builder
	fmt.Fprintf(&b, "flowchart %s\n", dirName(c.dir))
	id := map[*Node]string{}
	var all []*Node
	var walk func([]*Node)
	walk = func(ns []*Node) {
		for _, n := range ns {
			all = append(all, n)
			id[n] = fmt.Sprintf("n%d", len(all))
			walk(n.children)
		}
	}
	walk(c.nodes)

	var emit func(n *Node, indent string)
	emit = func(n *Node, indent string) {
		nid := id[n]
		if len(n.children) > 0 {
			fmt.Fprintf(&b, "%ssubgraph %s[%s]\n", indent, nid, quote(esc(n.Label)))
			if n.dir != nil {
				fmt.Fprintf(&b, "%s    direction %s\n", indent, dirName(*n.dir))
			}
			for _, ch := range n.children {
				emit(ch, indent+"    ")
			}
			fmt.Fprintf(&b, "%send\n", indent)
			return
		}
		if n.icon != "" {
			form := ""
			switch strings.ToLower(strings.TrimSpace(n.shape)) {
			case "circle":
				form = ", form: \"circle\""
			case "square", "rect", "rectangle":
				form = ", form: \"square\""
			case "rounded", "stadium", "oval":
				form = ", form: \"rounded\""
			}
			fmt.Fprintf(&b, "%s%s@{ label: %q, icon: %q%s }\n", indent, nid, n.Label, n.icon, form)
			return
		}
		fmt.Fprintf(&b, "%s%s%s\n", indent, nid, nodeShape(n))
	}
	for _, n := range c.nodes {
		emit(n, "    ")
	}
	emitted := 0
	for _, e := range c.edges {
		from, to := id[e.from], id[e.to]
		if from == "" || to == "" {
			continue
		}
		fmt.Fprintf(&b, "    %s %s %s\n", from, edgeArrow(e), to)
		parts := edgeStyleParts(e.style)
		if len(parts) > 0 {
			fmt.Fprintf(&b, "    linkStyle %d %s\n", emitted, strings.Join(parts, ","))
		}
		emitted++
	}
	for _, n := range all {
		parts := nodeStyleParts(n.style)
		if len(parts) > 0 {
			fmt.Fprintf(&b, "    style %s %s\n", id[n], strings.Join(parts, ","))
		}
	}
	return b.String()
}

func nodeStyleParts(s Style) []string {
	var parts []string
	fill := s.fill
	if fill == "" {
		fill = "transparent"
	}
	parts = append(parts, "fill:"+fill)
	if s.stroke != "" {
		parts = append(parts, "stroke:"+s.stroke)
	}
	if s.strokeWidth != nil {
		parts = append(parts, fmt.Sprintf("stroke-width:%v", *s.strokeWidth))
	}
	if s.color != "" {
		parts = append(parts, "color:"+s.color)
	}
	return parts
}

func edgeStyleParts(s Style) []string {
	var parts []string
	if s.stroke != "" {
		parts = append(parts, "stroke:"+s.stroke)
	}
	if s.strokeWidth != nil {
		parts = append(parts, fmt.Sprintf("stroke-width:%v", *s.strokeWidth))
	}
	if s.opacity != nil {
		parts = append(parts, fmt.Sprintf("opacity:%v", *s.opacity))
	}
	return parts
}

func nodeShape(n *Node) string {
	label := esc(n.Label)
	switch strings.ToLower(strings.TrimSpace(n.shape)) {
	case "diamond":
		return "{" + quote(label) + "}"
	case "circle":
		return "((" + quote(label) + "))"
	case "oval", "stadium":
		return "([" + quote(label) + "])"
	case "hexagon":
		return "{{" + quote(label) + "}}"
	case "subroutine":
		return "[[" + quote(label) + "]]"
	case "cylinder", "db":
		return "[(" + quote(label) + ")]"
	case "parallelogram":
		return "[/" + quote(label) + "/]"
	case "inv_parallelogram", "parallelogram_alt":
		return "[\\" + quote(label) + "\\]"
	case "trapezoid":
		return "[/" + quote(label) + "\\]"
	case "inv_trapezoid", "trapezoid_alt":
		return "[\\" + quote(label) + "/]"
	case "asymmetric", "flag":
		return ">" + quote(label) + "]"
	default:
		return "[" + quote(label) + "]"
	}
}

func edgeArrow(e *Edge) string {
	line := "--"
	switch e.style.arrowKind {
	case "thick":
		line = "=="
	case "dotted":
		line = "-."
	}
	left := ""
	switch e.style.arrowTail {
	case "arrow":
		left = "<"
	case "circle":
		left = "o"
	case "cross":
		left = "x"
	}
	right := ">"
	switch e.style.arrowHead {
	case "none":
		right = ""
	case "circle":
		right = "o"
	case "cross":
		right = "x"
	}
	if e.style.arrowKind == "dotted" {
		if e.Label == "" {
			r := right
			if r == ">" {
				r = "->"
			} else if r == "" {
				r = "-"
			}
			return left + "-." + r
		}
		return left + "-. " + esc(e.Label) + " .-" + right
	}
	if e.Label == "" {
		if right == "" {
			switch e.style.arrowKind {
			case "thick":
				return left + "==="
			default:
				return left + "---"
			}
		}
		return left + line + right
	}
	if right == "" {
		switch e.style.arrowKind {
		case "thick":
			return left + "===|" + esc(e.Label) + "|"
		default:
			return left + "---|" + esc(e.Label) + "|"
		}
	}
	return left + line + right + "|" + esc(e.Label) + "|"
}

func dirName(d direction) string {
	switch d {
	case dirUp:
		return "BT"
	case dirLeft:
		return "RL"
	case dirRight:
		return "LR"
	default:
		return "TD"
	}
}

func quote(s string) string { return "\"" + s + "\"" }

func esc(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "#quot;")
	s = strings.ReplaceAll(s, "|", "#124;")
	s = strings.ReplaceAll(s, "\n", "<br/>")
	return s
}
