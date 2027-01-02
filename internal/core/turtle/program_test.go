package turtle

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
)

func TestColorAlpha(t *testing.T) {
	p, lineErr := Compile("color 255, 0, 0, 128\n")
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	for !p.Done() {
		p.Advance()
	}
	if want := [4]uint8{255, 0, 0, 128}; p.state.penColor != want {
		t.Fatalf("pen color = %v, want %v", p.state.penColor, want)
	}

	p, lineErr = Compile("color \"red\"\n")
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	for !p.Done() {
		p.Advance()
	}
	if p.state.penColor[3] != 255 {
		t.Fatalf("named color alpha = %d, want 255", p.state.penColor[3])
	}
}

func TestCompileInvalidArgs(t *testing.T) {
	cases := []struct {
		code string
		line int
		msg  string
	}{
		{"step \"a\"\n", 1, "step expects a number"},
		{"step \"3\"\n", 1, "step expects a number"},
		{"color \"nope\"\n", 1, "invalid color"},
	}
	for _, tc := range cases {
		_, lineErr := Compile(tc.code)
		if lineErr == nil {
			t.Fatalf("%q: expected an error", tc.code)
		}
		if lineErr.Number != tc.line || lineErr.Msg != tc.msg {
			t.Fatalf("%q: error = %v, want line %d %q", tc.code, lineErr, tc.line, tc.msg)
		}
	}
}

func TestCompileSubSteps(t *testing.T) {
	p, lineErr := Compile("step 1000000\n")
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	if len(p.ops) != maxSubOps {
		t.Fatalf("sub-op count = %d, want %d", len(p.ops), maxSubOps)
	}
	var total float32
	for _, op := range p.ops {
		total += op.val
	}
	want := float32(1000000) * cell
	if math.Abs(float64(total-want)) > float64(want)*1e-4 {
		t.Fatalf("step total = %v, want %v", total, want)
	}

	p, lineErr = Compile("step -10\n")
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	if len(p.ops) != 25 || p.ops[0].val != -4 {
		t.Fatalf("negative sub-steps = %+v, want 25 steps of -4px", p.ops[:min(len(p.ops), 3)])
	}
}

func TestCompileLevelStartAndHome(t *testing.T) {
	level := Level{
		Start: Start{X: -2, Y: 1, Angle: 0},
		Stars: []Point{{-2, 1}},
	}
	p, lineErr := CompileLevel("step 1\nhome\n", level)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	for !p.Done() {
		p.Advance()
	}
	if p.state.x != -20 || p.state.y != 10 || p.state.angle != 0 {
		t.Fatalf("home = (%v, %v) @ %v, want start (-20, 10) @ 0", p.state.x, p.state.y, p.state.angle)
	}
	if !p.AllCollected() {
		t.Fatal("home did not collect the star at the start")
	}
}

func TestLevelBounds(t *testing.T) {
	level := Level{
		Start:     Start{X: -2, Y: 0},
		Stars:     []Point{{-2, 2}, {2, 2}},
		Obstacles: []Obstacle{{X: 4, Y: -1}},
	}
	min, max := levelBounds(level)
	if want := (pt{-20, -10}); min != want {
		t.Fatalf("min = %v, want %v", min, want)
	}
	if want := (pt{90, 40}); max != want {
		t.Fatalf("max = %v, want %v", max, want)
	}
}

func TestCompileLevelCollectAndStop(t *testing.T) {
	level := Level{
		Start: Start{X: -2, Y: 0, Angle: 90},
		Stars: []Point{{-2, 2}, {2, 2}},
	}
	p, lineErr := CompileLevel("step 2\nright 90\nstep 4\n", level)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	var collects int
	for _, o := range p.ops {
		if o.kind == "collect" {
			collects++
		}
	}
	if collects != 2 {
		t.Fatalf("collect events = %d, want 2", collects)
	}
	for !p.Done() {
		p.Advance()
	}
	if !p.AllCollected() || p.Stopped() {
		t.Fatalf("collected = %v, stopped = %v", p.Collected(), p.Stopped())
	}

	level.Start = Start{X: 0, Y: 0, Angle: 90}
	level.Stars = nil
	level.Obstacles = []Obstacle{{X: -1, Y: 2}}
	p, lineErr = CompileLevel("step 4\nstep 4\n", level)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	var hasStop bool
	for _, o := range p.ops {
		if o.kind == "stop" {
			hasStop = true
		}
	}
	if !hasStop || p.ops[len(p.ops)-1].kind != "stop" {
		t.Fatalf("stop not inserted at the end: %+v", p.ops)
	}
	for !p.Done() {
		p.Advance()
	}
	if !p.Stopped() || p.state.y > 20 {
		t.Fatalf("stopped = %v, y = %v, want true and y <= 20", p.Stopped(), p.state.y)
	}
}

func TestCompileUnaffected(t *testing.T) {
	p, lineErr := Compile("step 3\n")
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	if len(p.ops) != 8 || p.steps != 1 || p.lines != 1 {
		t.Fatalf("basic compile = %d ops, %d steps, %d lines", len(p.ops), p.steps, p.lines)
	}
	if p.AllCollected() || p.Stopped() || p.Collected() != nil {
		t.Fatal("basic compile should have no level events")
	}
}

func TestSVG(t *testing.T) {
	p, lineErr := Compile("color 255, 0, 0, 128\nwidth 3\nstep 10\nright 90\nstep 10\n")
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	for !p.Done() {
		p.Advance()
	}
	svg := string(p.SVG(false))
	for _, want := range []string{`<polyline`, `#ff0000`, `stroke-width:3`, `stroke-opacity:0.5019608`} {
		if !strings.Contains(svg, want) {
			t.Fatalf("SVG missing %q: %s", want, svg)
		}
	}
	if strings.Contains(svg, `<rect`) {
		t.Fatalf("SVG has a background rect: %s", svg)
	}
	if again := string(p.SVG(false)); again != svg {
		t.Fatal("SVG is not stable")
	}
}

func TestSVGSimplifiesFramePoints(t *testing.T) {
	p, lineErr := Compile("step 10\n") // 10 units = 100 px, split into 25 animation frames
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	for !p.Done() {
		p.Advance()
	}
	svg := string(p.SVG(false))
	if !strings.Contains(svg, `points="0,0 0,-100"`) {
		t.Fatalf("collinear frame points were not collapsed: %s", svg)
	}
	if _, after, ok := strings.Cut(svg, `points="`); ok {
		points := after
		points = points[:strings.Index(points, `"`)]
		if strings.ContainsAny(points, "eE") {
			t.Fatalf("points contain scientific notation: %s", points)
		}
	}
}

func TestSVGSimplifiesFoldBackExtremum(t *testing.T) {
	// Forward 10 units (100 px north), then back 3 (30 px south) in one stroke:
	// the turn-around point is collinear with its neighbours but outside the
	// a-c segment, so collinearity alone must not delete it.
	p, lineErr := Compile("step 10\nstep -3\n")
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	for !p.Done() {
		p.Advance()
	}
	svg := string(p.SVG(false))
	want := `points="0,0 0,-100 0,-70"`
	if !strings.Contains(svg, want) {
		got := svg
		if i := strings.Index(got, `points="`); i >= 0 {
			j := strings.Index(got[i+len(`points="`):], `"`)
			got = got[i : i+len(`points="`)+j+1]
		}
		t.Fatalf("fold-back stroke points = %q, want %q (farthest point must survive)", got, want)
	}
}

func TestSimplifyKeepsFoldPoint(t *testing.T) {
	pts := []pt{{0, 0}, {0, 96}, {0, 100}, {0, 96.25}, {0, 70}}
	got := simplify(pts)
	found := false
	for _, q := range got {
		if q.Y == 100 {
			found = true
		}
	}
	if !found {
		t.Fatalf("fold extremum must be kept, got %v", got)
	}
}

func TestCompileConcurrent(t *testing.T) {
	const n = 12 // exceeds maxConcurrentRuns to exercise slot waiting
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			code := fmt.Sprintf("step %d\nright %d", i+1, i+90)
			p, err := Compile(code)
			if err != nil {
				t.Errorf("Compile(%d): %v", i, err)
				return
			}
			if got := p.Steps(); got != 1 {
				t.Errorf("Compile(%d): steps = %d, want 1", i, got)
			}
			if got := p.Lines(); got != 2 {
				t.Errorf("Compile(%d): lines = %d, want 2", i, got)
			}
			var dist float32
			for _, o := range p.ops {
				if o.kind == "step" {
					dist += o.val
				}
			}
			if want := float32((i + 1) * cell); math.Abs(float64(dist-want)) > 0.01 {
				t.Errorf("Compile(%d): distance = %v, want %v", i, dist, want)
			}
		}(i)
	}
	wg.Wait()
}
