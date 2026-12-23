package flow

import (
	"strings"
	"testing"
)

const sample = `a := node("A").shape("diamond")
b := node("B").fill("red")
link(a, b, "hi")
`

func TestCompile(t *testing.T) {
	d, err := Compile(sample)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
	svg := string(d.SVG())
	if !strings.Contains(svg, "<svg") {
		t.Fatalf("not an SVG: %.120q", svg)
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
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
	svg := string(d.SVG())
	if strings.Contains(svg, "NaN") {
		t.Fatal("SVG contains NaN")
	}
}

func TestDirection(t *testing.T) {
	d, err := Compile(`direction("right")
a := node("A")
b := node("B")
link(a, b, "")`)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
}

func TestChinese(t *testing.T) {
	d, err := Compile(`a := node("开始")
b := node("结束")
link(a, b, "下一步")`)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
}

func TestEmpty(t *testing.T) {
	_, err := Compile("")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestContainer(t *testing.T) {
	d, err := Compile(`var x, y, z *Node
_ = node("A").body(func() {
	x = node("x")
	y = node("y")
	link(x, y, "inner")
})

b := node("B").body(func() {
	z = node("z")
})

link(x, b, "xb")
link(y, z, "yz")`)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
}

func TestNoArrow(t *testing.T) {
	d, err := Compile(`l := link(node("a"), node("b"))
l.noArrow()`)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
}
