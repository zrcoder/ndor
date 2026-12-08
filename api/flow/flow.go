// Diagram commands used by XGo code.
package flow

import (
	flowlib "github.com/zrcoder/ndor/internal/flow"
)

// Node adds a node to the diagram.
func Node(label string) *flowlib.Node {
	return flowlib.Global.NewNode(label)
}

// Connect adds an edge from a to b, labeled label. label may be empty.
func Connect(a, b *flowlib.Node, label string) *flowlib.Edge {
	return flowlib.Global.Connect(a, b, label)
}
