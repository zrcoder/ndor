package flow

import (
	"fmt"
	"strings"
	"sync"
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
	svg := string(d.SVG(false))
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
	svg := string(d.SVG(false))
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

func TestSequence(t *testing.T) {
	d, err := Compile(`sequence()
a := node("Alice")
b := node("Bob")
link(a, b, "Hello")
link(b, a, "Hi").dotted()`)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
}

func TestSequenceAutonumberActivate(t *testing.T) {
	d, err := Compile(`sequence()
autonumber()
user := node("User").shape("actor")
app := node("Web app")
auth := node("Identity provider")

link(user, app, "Sign in")
link(app, auth, "Exchange").activate()
link(auth, app, "Tokens").dotted().deactivate()`)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
}

func TestSequenceCommandStyle(t *testing.T) {
	d, err := Compile(`sequence
autonumber

a := node("Alice").shape("actor")
b := node("Bob")
link a, b, "Hi"
link(b, a, "Yo").dotted()`)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
}

func TestSequenceBlocksAndNotes(t *testing.T) {
	d, err := Compile(`sequence
a := node("A")
b := node("B")
loop "L"
	link a, b, "hi"
end
par "P"
	link a, b, "x"
and "Q"
	link b, a, "y"
end
critical "C"
	link a, b, "z"
option "O"
	link b, a, "w"
end
break_ "B"
	link a, b, "stop"
end
note "over", a, b, "note"
`)
	if err != nil {
		t.Fatal(err)
	}
	if d == nil || d.Scene == nil {
		t.Fatal("no scene")
	}
}

func TestCompileConcurrent(t *testing.T) {
	const n = 12 // exceeds maxConcurrentRuns to exercise slot waiting
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			label := fmt.Sprintf("node-%02d", i)
			d, lineErr := Compile(fmt.Sprintf("a := node(%q)\nb := node(%q)\nlink a, b", label, label+"-end"))
			if lineErr != nil {
				t.Errorf("Compile(%d): %v", i, lineErr)
				return
			}
			svg := string(d.SVG(false))
			for j := range n {
				other := fmt.Sprintf("node-%02d", j)
				if got := strings.Contains(svg, other); got != (j == i) {
					t.Errorf("diagram %d holds %q = %v", i, other, got)
				}
			}
		}(i)
	}
	wg.Wait()
}

// TestCompileTypeAnnotations locks the re-exported Node/Style/Edge type names:
// classfiles may declare them explicitly (nil var block, append, init form).
func TestCompileTypeAnnotations(t *testing.T) {
	blocks := []string{
		`var (
	prev *Node
	all  []*Node
	st   *Style
)
prev = node("A")
all = append(all, prev, node("B"))
st = style().stroke("#1565c0")
node("C").style(st)
link(prev, all[1]).style(st)`,
		`a := node("A")
var p *Node = a
b := node("B")
nodes := []*Node{p, b}
var e *Edge = link(nodes[0], nodes[1])
e.thick()`,
	}
	for i, src := range blocks {
		d, lineErr := Compile(src)
		if lineErr != nil {
			t.Fatalf("block %d: %v", i, lineErr)
		}
		if svg := string(d.SVG(false)); !strings.Contains(svg, "<svg") || strings.Contains(svg, "NaN") {
			t.Fatalf("block %d: bad svg", i)
		}
	}
}
