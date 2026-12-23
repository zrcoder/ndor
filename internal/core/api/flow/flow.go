package flow

import (
	flowlib "github.com/zrcoder/ndor/internal/core/flow"
)

type Node = flowlib.Node
type Style = flowlib.Style

// NewNode adds a node to the diagram.
func NewNode(label string) *Node {
	return flowlib.Global.NewNode(label)
}

// NewStyle creates a reusable style.
func NewStyle() *Style {
	return flowlib.NewStyle()
}

// Direction sets the overall layout direction: down (default), up, left or
// right.
func Direction(name string) {
	flowlib.Global.Direction(name)
}

// Sequence switches the diagram to a sequence diagram.
func Sequence() {
	flowlib.Global.Sequence()
}

// Autonumber enables message numbering in sequence diagrams.
func Autonumber() {
	flowlib.Global.Autonumber()
}

// Alt starts an alt block.
func Alt(label string) { flowlib.Global.Alt(label) }

// Else starts an else section in an alt block.
func Else(label string) { flowlib.Global.Else(label) }

// Opt starts an opt block.
func Opt(label string) { flowlib.Global.Opt(label) }

// Loop starts a loop block.
func Loop(label string) { flowlib.Global.Loop(label) }

// Par starts a par block.
func Par(label string) { flowlib.Global.Par(label) }

// And starts an and section in a par block.
func And(label string) { flowlib.Global.And(label) }

// Break starts a break block.
func Break(label string) { flowlib.Global.Break(label) }

// Critical starts a critical block.
func Critical(label string) { flowlib.Global.Critical(label) }

// Option starts an option section in a critical block.
func Option(label string) { flowlib.Global.Option(label) }

// Box starts a participant box.
func Box(label string) { flowlib.Global.Box(label) }

// End closes a sequence block.
func End() { flowlib.Global.End() }

// Activate activates a participant (sequence diagrams).
func Activate(n *Node) { flowlib.Global.Activate(n) }

// Deactivate deactivates a participant (sequence diagrams).
func Deactivate(n *Node) { flowlib.Global.Deactivate(n) }

// Create creates a participant at runtime (sequence diagrams).
func Create(n *Node) { flowlib.Global.Create(n) }

// Destroy destroys a participant (sequence diagrams).
func Destroy(n *Node) { flowlib.Global.Destroy(n) }

// Note adds a note. pos is "left", "right", or "over"; args are nodes and/or text.
func Note(pos string, args ...any) { flowlib.Global.Note(pos, args...) }

// Link adds an edge from a to b. label may be omitted.
func Link(a, b *Node, label ...string) *flowlib.Edge {
	s := ""
	if len(label) > 0 {
		s = label[0]
	}
	return flowlib.Global.Link(a, b, s)
}
