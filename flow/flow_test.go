package flow

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const sample = `a := node("A")
a.shape = "diamond"
b := node("B")
b.style = {
    fill: "red"
}
con := connect(a, b, "hi")
con.animated = true
`

func TestCompile(t *testing.T) {
	d, err := Compile(sample)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Nodes) != 2 || len(d.Edges) != 1 {
		t.Fatalf("got %d nodes, %d edges", len(d.Nodes), len(d.Edges))
	}
	if !d.Animated {
		t.Fatal("edge is not animated")
	}
	svg := string(d.SVG())
	if !strings.Contains(svg, "<svg") || !strings.Contains(svg, `class="flow-animated"`) {
		t.Fatalf("not an animated SVG: %.120q", svg)
	}
	if !strings.Contains(svg, `fill="#dc2626"`) {
		t.Fatalf("node fill not applied: %.120q", svg)
	}
}

func TestShapes(t *testing.T) {
	shapes := []string{
		"rectangle", "square", "page", "parallelogram", "document",
		"cylinder", "queue", "package", "step", "callout",
		"stored_data", "person", "diamond", "oval", "circle",
		"hexagon", "cloud",
	}
	var code strings.Builder
	for _, shape := range shapes {
		code.WriteString(`node("` + shape + `").shape("` + shape + `")` + "\n")
	}
	d, err := Compile(code.String())
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Nodes) != len(shapes) {
		t.Fatalf("nodes=%d want %d", len(d.Nodes), len(shapes))
	}
	svg := string(d.SVG())
	if strings.Contains(svg, "NaN") {
		t.Fatal("SVG contains NaN")
	}
	for _, node := range d.Nodes {
		if node.W <= 0 || node.H <= 0 {
			t.Errorf("%s: size %vx%v", node.Label, node.W, node.H)
		}
		paths := node.Paths()
		if len(paths) == 0 {
			t.Errorf("%s: no outline", node.Label)
		}
		for _, path := range paths {
			for _, c := range path.Commands {
				n := 2
				if c.Op == 'C' {
					n = 6
				}
				if c.Op == 'Z' {
					continue
				}
				for i := 0; i < n; i += 2 {
					if c.Args[i] < node.X-1 || c.Args[i] > node.X+node.W+1 ||
						c.Args[i+1] < node.Y-1 || c.Args[i+1] > node.Y+node.H+1 {
						t.Errorf("%s: point %v,%v outside box", node.Label, c.Args[i], c.Args[i+1])
					}
				}
			}
		}
	}
	// oval keeps the label's aspect ratio instead of collapsing to a circle
	o, err := Compile(`node("一个很长的椭圆形标签").shape("oval")`)
	if err != nil {
		t.Fatal(err)
	}
	if n := o.Nodes[0]; n.W <= n.H {
		t.Errorf("oval with a long label: %vx%v, want wider than tall", n.W, n.H)
	}
}

func TestEdgeSpread(t *testing.T) {
	d, err := Compile(`a := node("A")
b := node("B")
c := node("C")
d := node("D")
connect(a, b, "")
connect(a, c, "")
connect(a, d, "")
`)
	if err != nil {
		t.Fatal(err)
	}
	a := d.Nodes[0]
	e0, e1, e2 := d.Edges[0], d.Edges[1], d.Edges[2]
	for _, e := range d.Edges {
		if e.Start.Y != a.Y+a.H {
			t.Fatalf("edge start y = %v, want the bottom border %v", e.Start.Y, a.Y+a.H)
		}
	}
	if !(e0.Start.X < e1.Start.X && e1.Start.X < e2.Start.X) {
		t.Fatalf("edges stack on one point: %v %v %v", e0.Start.X, e1.Start.X, e2.Start.X)
	}
	if math.Abs(float64(e1.Start.X-(a.X+a.W/2))) > 0.01 {
		t.Fatalf("middle edge x = %v, want center %v", e1.Start.X, a.X+a.W/2)
	}
	for i, e := range d.Edges {
		b := d.Nodes[i+1]
		if e.End.X != b.X+b.W/2 || e.End.Y != b.Y {
			t.Fatalf("edge %d ends at %v,%v, want top center", i, e.End.X, e.End.Y)
		}
	}
}

func TestEdgeCenterOnCurvedShape(t *testing.T) {
	d, err := Compile(`a := node("判断").shape("diamond")
b := node("B")
c := node("C")
connect(a, b, "")
connect(a, c, "")
`)
	if err != nil {
		t.Fatal(err)
	}
	a := d.Nodes[0]
	for _, e := range d.Edges {
		if e.Start.X != a.X+a.W/2 || e.Start.Y != a.Y+a.H {
			t.Fatalf("diamond edge leaves the outline at %v,%v", e.Start.X, e.Start.Y)
		}
	}
}

func TestEdgeOrder(t *testing.T) {
	d, err := Compile(`a := node("A")
b := node("B")
w := node("Wide")
connect(b, w, "")
connect(a, w, "")
`)
	if err != nil {
		t.Fatal(err)
	}
	// a sits left of b but is connected last; the border spread must follow the
	// source positions, not the connect order, or the edges cross.
	aToW, bToW := d.Edges[1], d.Edges[0]
	if !(aToW.End.X < bToW.End.X) {
		t.Fatalf("target border out of order: a at %v, b at %v", aToW.End.X, bToW.End.X)
	}
}

func TestArrowHead(t *testing.T) {
	d, err := Compile(`a := node("A")
b := node("B")
connect(a, b, "")
`)
	if err != nil {
		t.Fatal(err)
	}
	e := d.Edges[0]
	h := e.Head()
	if h.Tip != e.End {
		t.Fatalf("tip %v, want the edge end %v", h.Tip, e.End)
	}
	if h.Tail[0] != e.Start {
		t.Fatalf("tail starts at %v, want %v", h.Tail[0], e.Start)
	}
	base := h.Tail[3]
	if dist := float32(math.Hypot(float64(h.Tip.X-base.X), float64(h.Tip.Y-base.Y))); math.Abs(float64(dist-10)) > 0.6 {
		t.Fatalf("arrow length %v, want about 10", dist)
	}
	if h.Tip.Y <= base.Y {
		t.Fatalf("arrow points away from the target: tip %v base %v", h.Tip, base)
	}
	if mid := (h.Left.X + h.Right.X) / 2; math.Abs(float64(mid-base.X)) > 0.01 {
		t.Fatalf("arrow base off-center: %v vs %v", mid, base.X)
	}
	if h.Left.Y != h.Right.Y {
		t.Fatalf("arrow base not level: %v %v", h.Left.Y, h.Right.Y)
	}
}

func TestCycle(t *testing.T) {
	d, err := Compile(`a := node("A")
b := node("B")
connect(a, b, "")
connect(b, a, "")
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Nodes) != 2 || d.W <= 0 || d.H <= 0 {
		t.Fatalf("cycle layout: %d nodes, %vx%v", len(d.Nodes), d.W, d.H)
	}
}

// TestDocsExamples compiles every XGo example in the Flow wiki, so the docs
// cannot drift into code the interpreter rejects.
func TestDocsExamples(t *testing.T) {
	files, err := filepath.Glob("../internal/app/assets/wiki/Flow.md")
	if err != nil {
		t.Fatal(err)
	}
	en, err := filepath.Glob("../internal/app/assets/wiki/en/Flow.md")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, en...)
	if len(files) < 2 {
		t.Fatalf("found %d wiki pages, want at least 2", len(files))
	}

	block := regexp.MustCompile("(?s)```c\\n(.*?)```")
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range block.FindAllStringSubmatch(string(data), -1) {
			if _, err := Compile(m[1]); err != nil {
				t.Errorf("%s: %v\n%s", file, err, m[1])
			}
		}
	}
}

func TestDirection(t *testing.T) {
	right, err := Compile(`direction("right")
a := node("A")
b := node("B")
connect(a, b, "")
`)
	if err != nil {
		t.Fatal(err)
	}
	a, b := right.Nodes[0], right.Nodes[1]
	if b.X < a.X+a.W {
		t.Fatalf("right layout: b at %v, want right of a ending at %v", b.X, a.X+a.W)
	}
	if math.Abs(float64(a.Y+a.H/2-(b.Y+b.H/2))) > 0.01 {
		t.Fatalf("right layout rows not level: %v vs %v", a.Y+a.H/2, b.Y+b.H/2)
	}
	if !(right.W > right.H) {
		t.Fatalf("right layout is %vx%v, want wider than tall", right.W, right.H)
	}

	up, err := Compile(`direction("up")
a := node("A")
b := node("B")
connect(a, b, "")
`)
	if err != nil {
		t.Fatal(err)
	}
	ua, ub := up.Nodes[0], up.Nodes[1]
	if ub.Y+ub.H > ua.Y {
		t.Fatalf("up layout: b at %v, want above a at %v", ub.Y, ua.Y)
	}

	down, err := Compile(`a := node("A")
b := node("B")
connect(a, b, "")
`)
	if err != nil {
		t.Fatal(err)
	}
	if down.Nodes[1].Y < down.Nodes[0].Y+down.Nodes[0].H {
		t.Fatalf("default layout is not top to bottom")
	}
}

func TestChain(t *testing.T) {
	d, err := Compile(`a := node("A").style({
    fill: "red",
}).shape("diamond")
b := node("B")
connect(a, b, "hi").animated(true)
node("C").shape("circle")
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Nodes) != 3 || d.Nodes[0].Kind() != "diamond" || !d.Animated {
		t.Fatalf("chain: %d nodes, kind %q, animated %v", len(d.Nodes), d.Nodes[0].Kind(), d.Animated)
	}
	if !strings.Contains(string(d.SVG()), `fill="#dc2626"`) {
		t.Fatal("chained style not applied")
	}
}

func TestNormalize(t *testing.T) {
	want := `a := node("A")
a.Shape = "diamond"
b := node("B")
b.Style = {
    "fill": "red",
}
con := connect(a, b, "hi")
con.Animated = true
`
	if got := normalize(sample); got != want {
		t.Fatalf("normalize:\n%s\nwant:\n%s", got, want)
	}
}
