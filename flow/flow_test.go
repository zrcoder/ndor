package flow

import (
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
	files, err := filepath.Glob("../cmd/gui/assets/wiki/flow/*.md")
	if err != nil {
		t.Fatal(err)
	}
	en, err := filepath.Glob("../cmd/gui/assets/wiki/flow/en/*.md")
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, en...)
	if len(files) < 4 {
		t.Fatalf("found %d wiki pages, want at least 4", len(files))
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
