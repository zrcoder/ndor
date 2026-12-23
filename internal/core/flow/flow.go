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
	Label     string
	shape     string
	icon      string
	style     Style
	children  []*Node
	dir       *direction
	box       string
	created   bool
	destroyed bool
	kind      string // sequence participant type
}

// Edge connects two nodes.
type Edge struct {
	from, to   *Node
	Label      string
	style      Style
	activate   bool
	deactivate bool
	async      bool
}

// Shape sets the node's shape and returns the node, for chaining.
func (n *Node) Shape(shape string) *Node { n.shape = shape; return n }

// Type sets the sequence participant type (boundary, control, entity, queue, database, collections).
func (n *Node) Type(kind string) *Node { n.kind = kind; return n }

// Create marks this participant as created at runtime (sequence diagrams).
func (n *Node) Create() *Node { n.created = true; return n }

// Destroy marks this participant as destroyed at runtime (sequence diagrams).
func (n *Node) Destroy() *Node { n.destroyed = true; return n }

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

// Activate activates the target participant (sequence diagrams).
func (e *Edge) Activate(v ...bool) *Edge {
	e.activate = len(v) == 0 || v[0]
	return e
}

// Deactivate deactivates the target participant (sequence diagrams).
func (e *Edge) Deactivate(v ...bool) *Edge {
	e.deactivate = len(v) == 0 || v[0]
	return e
}

// Async marks the message as async (sequence diagrams).
func (e *Edge) Async(v ...bool) *Edge {
	e.async = len(v) == 0 || v[0]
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

type diagramKind uint8

const (
	kindFlowchart diagramKind = iota
	kindSequence
)

type seqItem struct {
	kind  string // msg/alt/else/opt/loop/par/and/break/critical/option/box/end/activate/deactivate/destroy/note
	label string
	pos   string // note position
	edge  *Edge
	node  *Node
	node2 *Node
}

// Context collects the nodes and edges of one run.
type Context struct {
	kind       diagramKind
	autonumber bool
	nodes      []*Node
	edges      []*Edge
	seq        []seqItem
	dir        direction
	cur        *Node
	curBox     string
	blockStack []string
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

// Sequence switches the diagram to a sequence diagram.
func (c *Context) Sequence() { c.kind = kindSequence }

// Autonumber enables message numbering in sequence diagrams.
func (c *Context) Autonumber() { c.autonumber = true }

func (c *Context) pushBlock(kind, label string) {
	c.seq = append(c.seq, seqItem{kind: kind, label: label})
	c.blockStack = append(c.blockStack, kind)
}

// Alt starts an alt block.
func (c *Context) Alt(label string) { c.pushBlock("alt", label) }

// Else starts an else section in an alt block.
func (c *Context) Else(label string) { c.seq = append(c.seq, seqItem{kind: "else", label: label}) }

// Opt starts an opt block.
func (c *Context) Opt(label string) { c.pushBlock("opt", label) }

// Loop starts a loop block.
func (c *Context) Loop(label string) { c.pushBlock("loop", label) }

// Par starts a par block.
func (c *Context) Par(label string) { c.pushBlock("par", label) }

// And starts an and section in a par block.
func (c *Context) And(label string) { c.seq = append(c.seq, seqItem{kind: "and", label: label}) }

// Break starts a break block.
func (c *Context) Break(label string) { c.pushBlock("break", label) }

// Critical starts a critical block.
func (c *Context) Critical(label string) { c.pushBlock("critical", label) }

// Option starts an option section in a critical block.
func (c *Context) Option(label string) { c.seq = append(c.seq, seqItem{kind: "option", label: label}) }

// Box starts a participant box.
func (c *Context) Box(label string) {
	c.curBox = label
	c.blockStack = append(c.blockStack, "box")
}

// End closes a sequence block.
func (c *Context) End() {
	if len(c.blockStack) == 0 {
		return
	}
	if c.blockStack[len(c.blockStack)-1] == "box" {
		c.curBox = ""
		c.blockStack = c.blockStack[:len(c.blockStack)-1]
		return
	}
	c.blockStack = c.blockStack[:len(c.blockStack)-1]
	c.seq = append(c.seq, seqItem{kind: "end"})
}

// Activate activates a participant (sequence diagrams).
func (c *Context) Activate(n *Node) { c.seq = append(c.seq, seqItem{kind: "activate", node: n}) }

// Deactivate deactivates a participant (sequence diagrams).
func (c *Context) Deactivate(n *Node) { c.seq = append(c.seq, seqItem{kind: "deactivate", node: n}) }

// Destroy destroys a participant (sequence diagrams).
func (c *Context) Destroy(n *Node) {
	if n != nil {
		n.destroyed = true
	}
	c.seq = append(c.seq, seqItem{kind: "destroy", node: n})
}

// Create creates a participant at runtime (sequence diagrams).
func (c *Context) Create(n *Node) {
	if n != nil {
		n.created = true
	}
	c.seq = append(c.seq, seqItem{kind: "create", node: n})
}

// Note adds a note. pos is "left", "right", or "over".
func (c *Context) Note(pos string, args ...any) {
	pos = strings.ToLower(strings.TrimSpace(pos))
	it := seqItem{kind: "note", pos: pos}
	for _, a := range args {
		switch v := a.(type) {
		case *Node:
			if it.node == nil {
				it.node = v
			} else {
				it.node2 = v
			}
		case string:
			it.label = v
		}
	}
	c.seq = append(c.seq, it)
}

// Global is the context of the code being run.
var Global = &Context{}

// Reset clears Global for a new run.
func Reset() { Global = &Context{} }

// NewNode adds a node labeled label and returns it.
func (c *Context) NewNode(label string) *Node {
	n := &Node{Label: label, box: c.curBox}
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
	c.seq = append(c.seq, seqItem{kind: "msg", edge: e})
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
	if c.kind == kindSequence {
		return sequenceMermaid(c)
	}
	return flowchartMermaid(c)
}

func sequenceMermaid(c *Context) string {
	var b strings.Builder
	b.WriteString("sequenceDiagram\n")
	if c.autonumber {
		b.WriteString("    autonumber\n")
	}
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

	emitParticipant := func(n *Node) {
		kind := "participant"
		if strings.EqualFold(strings.TrimSpace(n.shape), "actor") {
			kind = "actor"
		}
		if n.kind != "" {
			fmt.Fprintf(&b, "    %s %s@{ \"type\": %q } as %s\n", kind, id[n], n.kind, quote(esc(n.Label)))
		} else {
			fmt.Fprintf(&b, "    %s %s as %s\n", kind, id[n], quote(esc(n.Label)))
		}
	}

	// emit participants, grouping by box; skip created participants (declared at create time)
	curBox := ""
	boxOpen := false
	for _, n := range all {
		if n.created {
			continue
		}
		if n.box != curBox {
			if boxOpen {
				b.WriteString("    end\n")
				boxOpen = false
			}
			curBox = n.box
			if curBox != "" {
				fmt.Fprintf(&b, "    box %s\n", esc(curBox))
				boxOpen = true
			}
		}
		emitParticipant(n)
	}
	if boxOpen {
		b.WriteString("    end\n")
	}

	for _, it := range c.seq {
		switch it.kind {
		case "msg":
			e := it.edge
			from, to := id[e.from], id[e.to]
			if from == "" || to == "" {
				continue
			}
			label := esc(e.Label)
			if label == "" {
				label = " "
			}
			target := to
			if e.activate {
				target = "+" + to
			} else if e.deactivate {
				target = "-" + to
			}
			fmt.Fprintf(&b, "    %s%s%s: %s\n", from, seqArrow(e), target, label)
		case "alt", "opt", "loop", "par", "break", "critical":
			fmt.Fprintf(&b, "    %s %s\n", it.kind, esc(it.label))
		case "else":
			fmt.Fprintf(&b, "    else %s\n", esc(it.label))
		case "and":
			fmt.Fprintf(&b, "    and %s\n", esc(it.label))
		case "option":
			fmt.Fprintf(&b, "    option %s\n", esc(it.label))
		case "end":
			b.WriteString("    end\n")
		case "activate", "deactivate":
			if nid := id[it.node]; nid != "" {
				fmt.Fprintf(&b, "    %s %s\n", it.kind, nid)
			}
		case "destroy":
			if nid := id[it.node]; nid != "" {
				fmt.Fprintf(&b, "    destroy %s\n", nid)
			}
		case "create":
			if n := it.node; n != nil {
				kind := "participant"
				if strings.EqualFold(strings.TrimSpace(n.shape), "actor") {
					kind = "actor"
				}
				if n.kind != "" {
					fmt.Fprintf(&b, "    create %s %s@{ \"type\": %q } as %s\n", kind, id[n], n.kind, quote(esc(n.Label)))
				} else {
					fmt.Fprintf(&b, "    create %s %s as %s\n", kind, id[n], quote(esc(n.Label)))
				}
			}
		case "note":
			who := ""
			if it.node != nil {
				who = id[it.node]
				if it.node2 != nil {
					who += "," + id[it.node2]
				}
			}
			if who == "" {
				fmt.Fprintf(&b, "    Note %s: %s\n", it.pos, esc(it.label))
			} else if it.pos == "over" {
				fmt.Fprintf(&b, "    Note over %s: %s\n", who, esc(it.label))
			} else {
				fmt.Fprintf(&b, "    Note %s of %s: %s\n", it.pos, who, esc(it.label))
			}
		}
	}
	return b.String()
}

func seqArrow(e *Edge) string {
	dotted := e.style.arrowKind == "dotted"
	cross := e.style.arrowHead == "cross" || e.style.arrowTail == "cross"
	open := e.style.arrowHead == "none" && e.style.arrowTail == "none"
	bi := e.style.arrowTail == "arrow"
	switch {
	case bi && dotted:
		return "<<-->>"
	case bi:
		return "<<->>"
	case cross && dotted:
		return "--x"
	case cross:
		return "-x"
	case e.async && dotted:
		return "--)"
	case e.async:
		return "-)"
	case dotted && open:
		return "-->"
	case dotted:
		return "-->>"
	case open:
		return "->"
	default:
		return "->>"
	}
}

func flowchartMermaid(c *Context) string {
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
