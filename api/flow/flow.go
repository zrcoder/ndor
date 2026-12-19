// Diagram commands used by XGo code.
package flow

import (
	flowlib "github.com/zrcoder/ndor/internal/core/flow"
)

type Node = flowlib.Node

// NewNode adds a node to the diagram.
func NewNode(label string) *Node {
	return flowlib.Global.NewNode(label)
}

// Direction sets the overall layout direction: down (default), up, left or
// right.
func Direction(name string) {
	flowlib.Global.Direction(name)
}

// Connect adds an edge from a to b, labeled label. label may be empty.
func Connect(a, b *Node, label string) *flowlib.Edge {
	return flowlib.Global.Connect(a, b, label)
}
