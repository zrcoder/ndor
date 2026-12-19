package flow

import (
	"strings"
	"testing"
)

const sample = `a := node("A")
a.shape = "diamond"
b := node("B")
b.style = {
    fill: "red"
}
connect(a, b, "hi")
`

func TestCompile(t *testing.T) {
	d, err := Compile(sample)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
	if d.W <= 0 || d.H <= 0 {
		t.Fatalf("bad size: %vx%v", d.W, d.H)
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
connect(a, b, "")`)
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
connect(a, b, "下一步")`)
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
	connect(x, y, "inner")
})

b := node("B").body(func() {
	z = node("z")
})

connect(x, b, "xb")
connect(y, z, "yz")`)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
}
