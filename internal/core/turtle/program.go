package turtle

import (
	"math"
	"strings"

	apiturtle "github.com/zrcoder/ndor/internal/core/api/turtle"
	"github.com/zrcoder/ndor/internal/core/turtle/xgo"
	corexgo "github.com/zrcoder/ndor/internal/core/xgo"
)

const (
	cell               = 10
	stepPixelsPerFrame = 4
	turnDegPerFrame    = 14
	// maxSubOps bounds compile-time allocation for huge step/turn values.
	maxSubOps = 1000
	// starHitRadius is the fixed pixel radius for collecting a star.
	starHitRadius = 12
	// obstacleW/H is the fixed tree size in user units; drawing and collision share it.
	obstacleW = 5
	obstacleH = 5
)

// Point and Start use turtle user units: 1 = cell pixels, +Y up.
type Point struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

type Start struct {
	X     float32 `json:"x"`
	Y     float32 `json:"y"`
	Angle float32 `json:"angle"` // degrees; 0 right, 90 up
}

// Obstacle is a tree at a level position; its size is fixed in code.
type Obstacle struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

// Level is the part of a level that affects simulation and drawing.
type Level struct {
	Background string     `json:"background"`
	Start      Start      `json:"start"`
	Stars      []Point    `json:"stars"`
	Obstacles  []Obstacle `json:"obstacles"`
}

// op is one micro-operation replayed by the app.
type op struct {
	kind  string
	val   float32
	color [4]uint8
}

// Program is a compiled turtle script that can be played back step by step.
type Program struct {
	state        state
	ops          []op
	idx          int
	level        *Level
	homePt       pt
	homeAngle    float32
	defaultColor [4]uint8
	collected    []bool
	stopped      bool
	steps        int
	lines        int
	viewMin      pt
	viewMax      pt
	ghost        []seg
}

// Compile runs xgo code and queues its drawing operations.
func Compile(code string) (*Program, *corexgo.LineError) {
	return compile(code, New())
}

// CompileLevel compiles code with level start, stars and obstacles.
func CompileLevel(code string, level Level) (*Program, *corexgo.LineError) {
	p, err := compile(code, NewLevel(level))
	if err != nil {
		return p, err
	}
	p.simulate()
	return p, nil
}

// NewLevel returns an idle program placed at the level's start.
func NewLevel(level Level) *Program {
	p := New()
	clone := level
	p.level = &clone
	p.homePt = pt{level.Start.X * cell, level.Start.Y * cell}
	p.viewMin, p.viewMax = levelBounds(level)
	p.homeAngle = level.Start.Angle
	p.defaultColor = levelPenColor()
	p.collected = make([]bool, len(level.Stars))
	p.state.x, p.state.y, p.state.angle = p.homePt.X, p.homePt.Y, p.homeAngle
	p.state.penColor = p.defaultColor
	p.state.flushCur()
	p.state.startCur()
	return p
}

// Build turns collected classfile commands into a runnable program.
func Build(cmds []apiturtle.Cmd) *Program {
	p := New()
	for _, cmd := range cmds {
		if cmd.Kind == "step" {
			p.steps++
		}
		val, perFrame := float32(cmd.Val), float64(stepPixelsPerFrame)
		switch cmd.Kind {
		case "step":
			val *= cell
		case "turn":
			perFrame = turnDegPerFrame
		default:
			p.ops = append(p.ops, op{kind: cmd.Kind, val: float32(cmd.Val), color: cmd.Color})
			continue
		}
		n := max(int(math.Ceil(math.Abs(float64(val))/perFrame)), 1)
		n = min(n, maxSubOps)
		for range n {
			p.ops = append(p.ops, op{kind: cmd.Kind, val: val / float32(n)})
		}
	}
	return p
}

// New returns an empty program with a cleared turtle.
func New() *Program {
	var s state
	s.clear()
	return &Program{state: s, homeAngle: 90, defaultColor: [4]uint8{20, 20, 20, 255}}
}

func compile(code string, p *Program) (*Program, *corexgo.LineError) {
	cmds, err := xgo.Run(code)
	if err != nil {
		return p, err
	}

	for line := range strings.SplitSeq(code, "\n") {
		s := strings.TrimSpace(line)
		if s != "" && !strings.HasPrefix(s, "//") {
			p.lines++
		}
	}
	for _, cmd := range cmds {
		if cmd.Kind == "step" {
			p.steps++
		}
		val, perFrame := float32(cmd.Val), float64(stepPixelsPerFrame)
		switch cmd.Kind {
		case "step":
			val *= cell
		case "turn":
			perFrame = turnDegPerFrame
		default:
			p.ops = append(p.ops, op{kind: cmd.Kind, val: float32(cmd.Val), color: cmd.Color})
			continue
		}
		n := max(int(math.Ceil(math.Abs(float64(val))/perFrame)), 1)
		n = min(n, maxSubOps)
		for range n {
			p.ops = append(p.ops, op{kind: cmd.Kind, val: val / float32(n)})
		}
	}
	return p, nil
}

// levelBounds returns the pixel rectangle covering the level's content.
func levelBounds(level Level) (pt, pt) {
	minX, minY := level.Start.X, level.Start.Y
	maxX, maxY := minX, minY
	include := func(x, y float32) {
		minX, maxX = min(minX, x), max(maxX, x)
		minY, maxY = min(minY, y), max(maxY, y)
	}
	for _, s := range level.Stars {
		include(s.X, s.Y)
	}
	for _, o := range level.Obstacles {
		include(o.X, o.Y)
		include(o.X+obstacleW, o.Y+obstacleH)
	}
	return pt{minX * cell, minY * cell}, pt{maxX * cell, maxY * cell}
}

// Advance applies the next queued operation.
func (p *Program) Advance() {
	if p.Done() {
		return
	}
	o := p.ops[p.idx]
	p.idx++

	switch o.kind {
	case "collect":
		i := int(o.val)
		if i >= 0 && i < len(p.collected) {
			p.collected[i] = true
		}
	case "stop":
		p.stopped = true
	default:
		p.apply(&p.state, o)
	}
}

// Done reports whether all queued operations have been applied.
func (p *Program) Done() bool { return p.idx >= len(p.ops) }

// Collected reports which stars the path has reached.
func (p *Program) Collected() []bool { return p.collected }

// SetGhost keeps another program's trail to draw as a light dashed guide.
func (p *Program) SetGhost(q *Program) {
	q.state.flushCur()
	p.ghost = q.state.segments
}

// AllCollected reports whether every star was reached.
func (p *Program) AllCollected() bool {
	if p.level == nil || len(p.collected) == 0 {
		return false
	}
	for _, ok := range p.collected {
		if !ok {
			return false
		}
	}
	return true
}
func (p *Program) Stopped() bool { return p.stopped }

func (p *Program) Steps() int { return p.steps }

func (p *Program) Lines() int { return p.lines }

// simulate walks the replay ops once, inserting collect and stop events.
func (p *Program) simulate() {
	sim := p.state
	sim.segments, sim.cur = nil, nil
	hit := make([]bool, len(p.level.Stars))
	ops := make([]op, 0, len(p.ops))
	for _, o := range p.ops {
		p.apply(&sim, o)
		ops = append(ops, o)
		q := pt{sim.x, sim.y}
		for i, s := range p.level.Stars {
			if hit[i] {
				continue
			}
			c := pt{s.X * cell, s.Y * cell}
			if math.Hypot(float64(q.X-c.X), float64(q.Y-c.Y)) <= starHitRadius {
				hit[i] = true
				ops = append(ops, op{kind: "collect", val: float32(i)})
			}
		}
		if p.blocked(q) {
			ops = append(ops, op{kind: "stop"})
			break
		}
	}
	p.ops = ops
}

func (p *Program) blocked(q pt) bool {
	for _, o := range p.level.Obstacles {
		x0, y0 := o.X*cell, o.Y*cell
		if q.X >= x0 && q.X <= x0+obstacleW*cell && q.Y >= y0 && q.Y <= y0+obstacleH*cell {
			return true
		}
	}
	return false
}

// apply runs one drawing op on t, using the program's home and pen defaults.
func (p *Program) apply(t *state, o op) {
	switch o.kind {
	case "step":
		t.step(o.val)
	case "turn":
		t.turn(o.val)
	case "penUp":
		t.penUp()
	case "penDown":
		t.penDown()
	case "setColor":
		t.setColor(o.color)
	case "setWidth":
		t.setWidth(o.val)
	case "clear":
		t.clearTo(p.homePt, p.homeAngle, p.defaultColor)
	case "home":
		t.homeTo(p.homePt, p.homeAngle)
	}
}
