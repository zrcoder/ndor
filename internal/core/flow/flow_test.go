package flow

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	model "github.com/zrcoder/ndor/internal/core/flow/model"
)

func TestDiagramPaintSteps(t *testing.T) {
	c := &model.Context{}
	a := c.NewNode("A")
	b := c.NewNode("B")
	c.Link(a, b, "hi")
	d, err := Build(c)
	if err != nil {
		t.Fatal(err)
	}
	total := d.Steps()
	if total == 0 {
		t.Fatal("steps = 0, want drawn items")
	}
	for _, n := range []int{0, total / 2, total} {
		ui.Render(func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
				d.Paint(p, r, n)
			})
		}, 120, 120, 1)
	}
}

func TestMermaidEdgeKinds(t *testing.T) {
	c := &model.Context{}
	a := c.NewNode("A")
	b := c.NewNode("B")
	c.Link(a, b, "x").Thick()
	c.Link(a, b, "").Dotted()
	c.Link(a, b, "").Bi()
	c.Link(a, b, "").Head("cross")
	c.Link(a, b, "").NoArrow()
	c.Link(a, b, "hi").NoArrow()

	s := c.Mermaid()
	for _, want := range []string{"==>|x|", "-.->", "<-->", "--x", "n1 --- n2", "n1 ---|hi| n2"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
}

func TestNoArrowBuilds(t *testing.T) {
	c := &model.Context{}
	a := c.NewNode("a")
	b := c.NewNode("b")
	c.Link(a, b, "").NoArrow()
	c.Link(a, b, "hi").NoArrow()
	if _, err := Build(c); err != nil {
		t.Fatal(err)
	}
}

func TestSequenceMermaid(t *testing.T) {
	c := &model.Context{}
	c.Sequence()
	a := c.NewNode("Alice")
	b := c.NewNode("Bob")
	c.Link(a, b, "Hello")
	c.Link(b, a, "Hi").Dotted()
	s := c.Mermaid()
	for _, want := range []string{"sequenceDiagram", "participant n1 as Alice", "n1->>n2: Hello", "n2-->>n1: Hi"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
	if _, err := Build(c); err != nil {
		t.Fatal(err)
	}
}

func TestSequenceActor(t *testing.T) {
	c := &model.Context{}
	c.Sequence()
	a := c.NewNode("User").Shape("actor")
	b := c.NewNode("API")
	c.Link(a, b, "call")
	s := c.Mermaid()
	if !strings.Contains(s, "actor n1 as User") {
		t.Fatalf("missing actor in:\n%s", s)
	}
	if _, err := Build(c); err != nil {
		t.Fatal(err)
	}
}

func TestSequenceSVGLabelsNoExtraQuotes(t *testing.T) {
	c := &model.Context{}
	c.Sequence()
	c.Box("External")
	a := c.NewNode("Alice").Shape("actor").Type("actor")
	c.End()
	b := c.NewNode("Web app")
	c.Link(a, b, `Click "Sign in"`)
	c.Create(c.NewNode("Worker").Type("database"))
	src := c.Mermaid()
	if strings.Contains(src, `as "`) {
		t.Fatalf("unexpected quotes in sequence mermaid:\n%s", src)
	}
	d, err := Build(c)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(d.SVG(false))
	for _, want := range []string{"Alice", "Web app", "Worker", "External", `Click &quot;Sign in&quot;`} {
		if !strings.Contains(svg, want) {
			t.Fatalf("missing %q in SVG:\n%s", want, svg)
		}
	}
	for _, unwanted := range []string{`&quot;Alice&quot;`, `&quot;Web app&quot;`, `&quot;Worker&quot;`, `&quot;External&quot;`} {
		if strings.Contains(svg, unwanted) {
			t.Fatalf("unexpected quoted label %q in SVG:\n%s", unwanted, svg)
		}
	}
}

func TestSequenceAutonumberActivate(t *testing.T) {
	c := &model.Context{}
	c.Sequence()
	c.Autonumber()
	a := c.NewNode("A")
	b := c.NewNode("B")
	c.Link(a, b, "hi").Activate()
	c.Link(b, a, "ok").Dotted().Deactivate()
	s := c.Mermaid()
	for _, want := range []string{"autonumber", "n1->>+n2: hi", "n2-->>-n1: ok"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
	if _, err := Build(c); err != nil {
		t.Fatal(err)
	}
}

func TestSequenceBlocks(t *testing.T) {
	c := &model.Context{}
	c.Sequence()
	a := c.NewNode("A")
	b := c.NewNode("B")
	c.Link(a, b, "hi").Activate()
	c.Alt("yes")
	c.Link(b, a, "ok").Dotted()
	c.Else("no")
	c.Link(b, a, "bad").Dotted()
	c.End()
	c.Deactivate(b)
	c.Opt("maybe")
	c.Link(a, b, "ping")
	c.End()
	s := c.Mermaid()
	for _, want := range []string{"alt yes", "else no", "end", "deactivate n2", "opt maybe"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in:\n%s", want, s)
		}
	}
	if _, err := Build(c); err != nil {
		t.Fatal(err)
	}
}

func TestMermaidLinkStyleIndexSkipsInvalidEdge(t *testing.T) {
	c := &model.Context{}
	a := c.NewNode("A")
	b := c.NewNode("B")
	ghost := &model.Node{Label: "ghost"} // not in context
	c.Link(a, ghost, "bad").Stroke("red")
	c.Link(a, b, "ok").Stroke("blue")

	s := c.Mermaid()
	if strings.Contains(s, "linkStyle 1") || !strings.Contains(s, "linkStyle 0 stroke:blue") {
		t.Fatalf("unexpected linkStyle index:\n%s", s)
	}
}

func TestMermaidNodeIcon(t *testing.T) {
	c := &model.Context{}
	c.NewNode("DB").Icon("fa:fa-database").Shape("cylinder")
	c.NewNode("User").Icon("fa:fa-user").Shape("circle")
	c.NewNode("Plain")
	s := c.Mermaid()
	if !strings.Contains(s, `n1@{ label: "DB", icon: "fa:fa-database" }`) {
		t.Fatalf("missing icon node:\n%s", s)
	}
	if !strings.Contains(s, `n2@{ label: "User", icon: "fa:fa-user", form: "circle" }`) {
		t.Fatalf("missing icon form:\n%s", s)
	}
	if !strings.Contains(s, `n3["Plain"]`) {
		t.Fatalf("plain node changed:\n%s", s)
	}
	if _, err := Build(c); err != nil {
		t.Fatal(err)
	}
}
