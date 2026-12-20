package flow

import (
	"strings"
	"testing"
)

func TestMermaidEdgeKinds(t *testing.T) {
	Reset()
	a := Global.NewNode("A")
	b := Global.NewNode("B")
	Global.Link(a, b, "x").SetThick()
	Global.Link(a, b, "").SetDotted()
	Global.Link(a, b, "").SetBi()
	Global.Link(a, b, "").SetHead("cross")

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
	Global.Link(a, ghost, "bad").SetStroke("red")
	Global.Link(a, b, "ok").SetStroke("blue")

	s := mermaid(Global)
	if strings.Contains(s, "linkStyle 1") || !strings.Contains(s, "linkStyle 0 stroke:blue") {
		t.Fatalf("unexpected linkStyle index:\n%s", s)
	}
}
