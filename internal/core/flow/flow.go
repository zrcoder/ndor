package flow

import (
	"fmt"
	"strings"

	"github.com/firede/limu"
	"github.com/firede/limu/diagram"
	"github.com/firede/limu/layout"
	"github.com/firede/limu/limumygo"
	"github.com/firede/limu/scene"
)

// Node is one node of a diagram.
type Node struct {
	Label    string
	Shape    string
	Style    map[string]any
	children []*Node
}

// Edge connects two nodes.
type Edge struct {
	from, to *Node
	Label    string
}

// SetShape sets the node's shape and returns the node, for chaining.
func (n *Node) SetShape(shape string) *Node { n.Shape = shape; return n }

// SetStyle sets the node's style and returns the node, for chaining.
func (n *Node) SetStyle(style map[string]any) *Node { n.Style = style; return n }

// SetBody makes the node a container and runs fn to build its children.
func (n *Node) SetBody(fn func()) *Node {
	if fn == nil {
		return n
	}
	old := Global.cur
	Global.cur = n
	fn()
	Global.cur = old
	return n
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
	if c.cur != nil {
		c.cur.children = append(c.cur.children, n)
	} else {
		c.nodes = append(c.nodes, n)
	}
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
	Scene *scene.Scene
	W, H  float32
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
	return &Diagram{Scene: sc, W: float32(sc.Width), H: float32(sc.Height)}, nil
}

func mermaid(c *Context) string {
	dir := "TD"
	switch c.dir {
	case dirUp:
		dir = "BT"
	case dirLeft:
		dir = "RL"
	case dirRight:
		dir = "LR"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "flowchart %s\n", dir)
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
			for _, ch := range n.children {
				emit(ch, indent+"    ")
			}
			fmt.Fprintf(&b, "%send\n", indent)
			return
		}
		fmt.Fprintf(&b, "%s%s%s\n", indent, nid, nodeShape(n))
	}
	for _, n := range c.nodes {
		emit(n, "    ")
	}
	for _, e := range c.edges {
		from, to := id[e.from], id[e.to]
		if from == "" || to == "" {
			continue
		}
		arrow := "-->"
		if e.Label != "" {
			arrow = fmt.Sprintf("-->|%s|", esc(e.Label))
		}
		fmt.Fprintf(&b, "    %s %s %s\n", from, arrow, to)
	}
	for _, n := range all {
		var parts []string
		if _, ok := n.Style["fill"]; !ok {
			parts = append(parts, "fill:transparent")
		}
		for _, k := range []string{"fill", "stroke", "color", "stroke-width"} {
			if v, ok := n.Style[k]; ok {
				parts = append(parts, fmt.Sprintf("%s:%v", k, v))
			}
		}
		if len(parts) > 0 {
			fmt.Fprintf(&b, "    style %s %s\n", id[n], strings.Join(parts, ","))
		}
	}
	return b.String()
}

func nodeShape(n *Node) string {
	label := esc(n.Label)
	switch strings.ToLower(strings.TrimSpace(n.Shape)) {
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
	case "trapezoid":
		return "[/" + quote(label) + "\\]"
	default:
		return "[" + quote(label) + "]"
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
