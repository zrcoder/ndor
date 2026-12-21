package turtle

import (
	"math"
	"strings"

	api "github.com/zrcoder/ndor/internal/core/api/turtle"
	"github.com/zrcoder/ndor/internal/core/turtle/xgo"
	"github.com/zrcoder/ndor/internal/core/xgoerr"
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

// New returns an empty program with a cleared turtle.
func New() *Program {
	var s state
	s.clear()
	return &Program{state: s, defaultColor: [4]uint8{20, 20, 20, 255}}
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

// Compile runs xgo code and queues its drawing operations.
func Compile(code string) (*Program, *xgoerr.LineError) {
	return compile(code, New())
}

// CompileLevel compiles code with level start, stars and obstacles.
func CompileLevel(code string, level Level) (*Program, *xgoerr.LineError) {
	p, err := compile(code, NewLevel(level))
	if err != nil {
		return p, err
	}
	p.simulate()
	return p, nil
}

func compile(code string, p *Program) (*Program, *xgoerr.LineError) {
	api.CmdQueue = nil
	xgoerr.TakeGlobalErr() // discard any error left by the previous compile
	if err := xgo.Run(code); err != nil {
		return p, err
	}
	if err := xgoerr.TakeGlobalErr(); err != nil {
		err.Number = xgoerr.FindLine(code, err.Flag)
		return p, err
	}

	for line := range strings.SplitSeq(code, "\n") {
		s := strings.TrimSpace(line)
		if s != "" && !strings.HasPrefix(s, "//") {
			p.lines++
		}
	}
	for _, cmd := range api.CmdQueue {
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

// simulate walks the replay ops once, inserting collect and stop events.
func (p *Program) simulate() {
	sim := p.state
	sim.segments, sim.cur = nil, nil
	hit := make([]bool, len(p.level.Stars))
	ops := make([]op, 0, len(p.ops))
	for _, o := range p.ops {
		switch o.kind {
		case "step":
			sim.step(o.val)
		case "turn":
			sim.turn(o.val)
		case "penUp":
			sim.penUp()
		case "penDown":
			sim.penDown()
		case "setColor":
			sim.setColor(o.color)
		case "setWidth":
			sim.setWidth(o.val)
		case "clear":
			sim.clearTo(p.homePt, p.homeAngle, p.defaultColor)
		case "home":
			sim.homeTo(p.homePt, p.homeAngle)
		}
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

// Done reports whether all queued operations have been applied.
func (p *Program) Done() bool { return p.idx >= len(p.ops) }

// Advance applies the next queued operation.
func (p *Program) Advance() {
	if p.Done() {
		return
	}
	o := p.ops[p.idx]
	p.idx++

	switch o.kind {
	case "step":
		p.state.step(o.val)
	case "turn":
		p.state.turn(o.val)
	case "penUp":
		p.state.penUp()
	case "penDown":
		p.state.penDown()
	case "setColor":
		p.state.setColor(o.color)
	case "setWidth":
		p.state.setWidth(o.val)
	case "clear":
		if p.level != nil {
			p.state.clearTo(p.homePt, p.homeAngle, p.defaultColor)
		} else {
			p.state.clear()
		}
	case "home":
		if p.level != nil {
			p.state.homeTo(p.homePt, p.homeAngle)
		} else {
			p.state.home()
		}
	case "collect":
		i := int(o.val)
		if i >= 0 && i < len(p.collected) {
			p.collected[i] = true
		}
	case "stop":
		p.stopped = true
	}
}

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
func (p *Program) Steps() int    { return p.steps }
func (p *Program) Lines() int    { return p.lines }
