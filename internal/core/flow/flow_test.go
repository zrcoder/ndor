package flow

import (
	"strings"
	"testing"
)

func TestMermaidEdgeKinds(t *testing.T) {
	Reset()
	a := Global.NewNode("A")
	b := Global.NewNode("B")
	Global.Link(a, b, "x").Thick()
	Global.Link(a, b, "").Dotted()
	Global.Link(a, b, "").Bi()
	Global.Link(a, b, "").Head("cross")

	s := mermaid(Global)
	for _, want := range []string{"==>|x|", "-.->", "<-->", "--x"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
}

func TestMermaidLinkStyleIndexSkipsInvalidEdge(t *testing.T) {
	Reset()
	a := Global.NewNode("A")
	b := Global.NewNode("B")
	ghost := &Node{Label: "ghost"} // not in context
	Global.Link(a, ghost, "bad").Stroke("red")
	Global.Link(a, b, "ok").Stroke("blue")

	s := mermaid(Global)
	if strings.Contains(s, "linkStyle 1") || !strings.Contains(s, "linkStyle 0 stroke:blue") {
		t.Fatalf("unexpected linkStyle index:\n%s", s)
	}
}
