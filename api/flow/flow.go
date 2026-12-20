// Diagram commands used by XGo code.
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

// Link adds an edge from a to b. label may be omitted.
func Link(a, b *Node, label ...string) *flowlib.Edge {
	s := ""
	if len(label) > 0 {
		s = label[0]
	}
	return flowlib.Global.Link(a, b, s)
}
