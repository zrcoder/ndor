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

func TestSequenceMermaid(t *testing.T) {
	Reset()
	Global.Sequence()
	a := Global.NewNode("Alice")
	b := Global.NewNode("Bob")
	Global.Link(a, b, "Hello")
	Global.Link(b, a, "Hi").Dotted()
	s := mermaid(Global)
	for _, want := range []string{"sequenceDiagram", `participant n1 as "Alice"`, "n1->>n2: Hello", "n2-->>n1: Hi"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
	if _, err := Build(Global); err != nil {
		t.Fatal(err)
	}
}

func TestSequenceActor(t *testing.T) {
	Reset()
	Global.Sequence()
	a := Global.NewNode("User").Shape("actor")
	b := Global.NewNode("API")
	Global.Link(a, b, "call")
	s := mermaid(Global)
	if !strings.Contains(s, `actor n1 as "User"`) {
		t.Fatalf("missing actor in:\n%s", s)
	}
	if _, err := Build(Global); err != nil {
		t.Fatal(err)
	}
}

func TestSequenceAutonumberActivate(t *testing.T) {
	Reset()
	Global.Sequence()
	Global.Autonumber()
	a := Global.NewNode("A")
	b := Global.NewNode("B")
	Global.Link(a, b, "hi").Activate()
	Global.Link(b, a, "ok").Dotted().Deactivate()
	s := mermaid(Global)
	for _, want := range []string{"autonumber", "n1->>+n2: hi", "n2-->>-n1: ok"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
	if _, err := Build(Global); err != nil {
		t.Fatal(err)
	}
}

func TestSequenceBlocks(t *testing.T) {
	Reset()
	Global.Sequence()
	a := Global.NewNode("A")
	b := Global.NewNode("B")
	Global.Link(a, b, "hi").Activate()
	Global.Alt("yes")
	Global.Link(b, a, "ok").Dotted()
	Global.Else("no")
	Global.Link(b, a, "bad").Dotted()
	Global.End()
	Global.Deactivate(b)
	Global.Opt("maybe")
	Global.Link(a, b, "ping")
	Global.End()
	s := mermaid(Global)
	for _, want := range []string{"alt yes", "else no", "end", "deactivate n2", "opt maybe"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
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
