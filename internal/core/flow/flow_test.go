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
	Global.Link(a, b, "").NoArrow()
	Global.Link(a, b, "hi").NoArrow()

	s := mermaid(Global)
	for _, want := range []string{"==>|x|", "-.->", "<-->", "--x", "n1 --- n2", "n1 ---|hi| n2"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
}

func TestNoArrowBuilds(t *testing.T) {
	Reset()
	a := Global.NewNode("a")
	b := Global.NewNode("b")
	Global.Link(a, b, "").NoArrow()
	Global.Link(a, b, "hi").NoArrow()
	if _, err := Build(Global); err != nil {
		t.Fatal(err)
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

func TestMermaidNodeIcon(t *testing.T) {
	Reset()
	Global.NewNode("DB").Icon("fa:fa-database").Shape("cylinder")
	Global.NewNode("User").Icon("fa:fa-user").Shape("circle")
	Global.NewNode("Plain")
	s := mermaid(Global)
	if !strings.Contains(s, `n1@{ label: "DB", icon: "fa:fa-database" }`) {
		t.Fatalf("missing icon node:\n%s", s)
	}
	if !strings.Contains(s, `n2@{ label: "User", icon: "fa:fa-user", form: "circle" }`) {
		t.Fatalf("missing icon form:\n%s", s)
	}
	if !strings.Contains(s, `n3["Plain"]`) {
		t.Fatalf("plain node changed:\n%s", s)
	}
	if _, err := Build(Global); err != nil {
		t.Fatal(err)
	}
}
