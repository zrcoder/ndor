package turtle

import (
	"fmt"
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/internal/sketch"
)

// Draw renders the background, grid, level items, trail and the gopher in r.
func (p *Program) Draw(painter *ui.Painter, r ui.Rect, gopher *ui.Bitmap) {
	// Screen center shows the middle of the level, scaled to fit after 10x growth.
	scale := float32(1)
	if p.level != nil {
		const margin = 24
		scale = min(r.W/(p.viewMax.X-p.viewMin.X+2*margin), r.H/(p.viewMax.Y-p.viewMin.Y+2*margin), 1)
	}
	centerX, centerY := (p.viewMin.X+p.viewMax.X)/2*scale, (p.viewMin.Y+p.viewMax.Y)/2*scale
	cx, cy := r.X+r.W/2-centerX, r.Y+r.H/2+centerY
	gridStep := cell * scale

	light := true
	if p.level != nil {
		bg, ok := parseCSSColor(p.level.Background)
		if !ok {
			bg = s.RGB(248, 250, 252)
		}
		painter.Fill(r, bg, 0)
		light = isLight(bg)
	}

	// Grid lines darken with distance from the origin; the axes are strongest.
	gridColor := func(k int) s.Color {
		base := uint8(0)
		if !light {
			base = 255
		}
		switch {
		case k == 0:
			return s.RGBA(base, base, base, 0.28)
		case k%5 == 0:
			return s.RGBA(base, base, base, 0.16)
		}
		return s.RGBA(base, base, base, 0.08)
	}

	strokeGrid := func(x0, y0, x1, y1 float32, col s.Color) {
		ln := ui.Path{}
		ln.MoveTo(x0, y0).LineTo(x1, y1)
		painter.StrokePath(&ln, 1, col)
	}

	for k := int(math.Ceil(float64(r.X-cx) / float64(gridStep))); k <= int(math.Floor(float64(r.X+r.W-cx)/float64(gridStep))); k++ {
		x := cx + float32(k)*gridStep
		strokeGrid(x, r.Y, x, r.Y+r.H, gridColor(k))
	}
	for k := int(math.Ceil(float64(r.Y-cy) / float64(gridStep))); k <= int(math.Floor(float64(r.Y+r.H-cy)/float64(gridStep))); k++ {
		y := cy + float32(k)*gridStep
		strokeGrid(r.X, y, r.X+r.W, y, gridColor(k))
	}

	sx := func(q pt) float32 { return cx + q.X*scale }
	sy := func(q pt) float32 { return cy - q.Y*scale }

	if p.level != nil {
		drawObstacles(painter, p.level.Obstacles, cx, cy, scale)
	}

	strokeSeg := func(sg seg, idx int) {
		if len(sg.pts) < 2 {
			return
		}
		col := s.RGBA(sg.color[0], sg.color[1], sg.color[2], float32(sg.color[3])/255)
		if sketch.On() {
			data := turtleRoughPath(sg.pts, sx, sy)
			opts := sketch.Options(1, turtleSegmentSeed(sg, idx))
			d := sketch.Gen.Path(data, opts)
			ln := ui.Path{}
			ln.Cap(ui.RoundCap).Join(ui.RoundJoin)
			sketch.Add(&ln, d, nil)
			painter.StrokePath(&ln, sg.width, col)
			return
		}
		ln := ui.Path{}
		ln.MoveTo(sx(sg.pts[0]), sy(sg.pts[0]))
		for _, q := range sg.pts[1:] {
			ln.LineTo(sx(q), sy(q))
		}
		painter.StrokePath(&ln, sg.width, col)
	}
	// The planned path shows as a light blue dashed guide until the code runs.
	if len(p.ghost) > 0 {
		for _, sg := range p.ghost {
			if len(sg.pts) < 2 {
				continue
			}
			ln := ui.Path{}
			ln.MoveTo(sx(sg.pts[0]), sy(sg.pts[0]))
			for _, q := range sg.pts[1:] {
				ln.LineTo(sx(q), sy(q))
			}
			ln.Dash(0, 5, 5)
			painter.StrokePath(&ln, 1.5, s.RGBA(120, 180, 240, 0.75))
		}
	}
	for i, sg := range p.state.segments {
		strokeSeg(sg, i)
	}
	if len(p.state.cur) > 0 {
		strokeSeg(seg{pts: p.state.cur, color: p.state.penColor, width: p.state.penWidth}, len(p.state.segments))
	}

	// Stars go on top of the trail so the line never hides them.
	if p.level != nil {
		for i, s := range p.level.Stars {
			drawStar(painter, sx(pt{s.X * cell, s.Y * cell}), sy(pt{s.X * cell, s.Y * cell}), i < len(p.collected) && p.collected[i])
		}
	}

	pos := pt{p.state.x, p.state.y}
	drawGopher(painter, gopher, sx(pos), sy(pos), p.state.angle)
}

func parseCSSColor(v string) (s.Color, bool) {
	c, err := s.ParseHex(v)
	if err != nil {
		return s.Color{}, false
	}
	return c, true
}

func isLight(c s.Color) bool {
	return int(c.R)*299+int(c.G)*587+int(c.B)*114 > 150000
}

// drawObstacles draws every obstacle as a fixed-size tree; all of them block.
func drawObstacles(p *ui.Painter, obstacles []Obstacle, cx, cy, scale float32) {
	for _, o := range obstacles {
		x, y := cx+o.X*cell*scale, cy-(o.Y+obstacleH)*cell*scale
		w, h := obstacleW*cell*scale, obstacleH*cell*scale
		p.Fill(ui.Rect{X: x + w*0.38, Y: y + h*0.5, W: w * 0.24, H: h * 0.5}, s.RGB(140, 100, 60), 2)
		path := ui.Path{}
		path.Circle(x+w/2, y+h*0.45, min(w, h)*0.42)
		p.FillPath(&path, s.RGB(60, 160, 80))
		p.StrokePath(&path, 1.5, s.RGB(35, 110, 55))
	}
}

func turtleRoughPath(pts []pt, sx, sy func(pt) float32) string {
	var b strings.Builder
	for i, q := range pts {
		if i == 0 {
			fmt.Fprintf(&b, "M%.2f %.2f", sx(q), sy(q))
		} else {
			fmt.Fprintf(&b, " L%.2f %.2f", sx(q), sy(q))
		}
	}
	return b.String()
}

func turtleSegmentSeed(s seg, idx int) uint32 {
	h := uint32(2166136261)
	for _, q := range s.pts {
		h = (h ^ uint32(math.Round(float64(q.X)*8))) * 16777619
		h = (h ^ uint32(math.Round(float64(q.Y)*8))) * 16777619
	}
	h = h ^ uint32(idx+1)*2246822519
	if h == 0 {
		return 1
	}
	return h
}

// drawStar fills and outlines stars; collected stars use brighter colors.
func drawStar(p *ui.Painter, x, y float32, collected bool) {
	const radius = gopherDrawSize * 0.6 // star tips stay visible around the gopher sprite
	path := ui.Path{}
	for k := range 10 {
		r := float32(radius)
		if k%2 == 1 {
			r *= 0.45
		}
		a := -math.Pi/2 + float64(k)*math.Pi/5
		px, py := x+float32(math.Cos(a))*r, y+float32(math.Sin(a))*r
		if k == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	path.Close()
	fill, outline := s.RGB(170, 175, 180), s.RGB(110, 115, 120)
	if collected {
		fill, outline = s.RGB(255, 205, 60), s.RGB(180, 130, 20)
	}
	p.FillPath(&path, fill)
	p.StrokePath(&path, 1.5, outline)
}

// drawGopher draws the gopher sprite at (x, y) rotated by angle.
func drawGopher(p *ui.Painter, sprite *ui.Bitmap, x, y, angle float32) {
	// ui.Rotation is clockwise in screen space; turtle angle is math space (+Y up, 0 right).
	// The gopher faces up by default, so screen rotation is 90 - angle.
	screenAngle := 90 - angle

	p.Transform(ui.Rotation(screenAngle).Around(x, y), func() {
		dst := ui.Rect{X: x - gopherDrawSize/2, Y: y - gopherDrawSize/2, W: gopherDrawSize, H: gopherDrawSize}
		p.ImageRegion(sprite, ui.Rect{}, dst, ui.ImageOptions{})
	})
}

const gopherDrawSize = 35

// levelPenColor is the default pen color: golden yellow.
func levelPenColor() [4]uint8 {
	return [4]uint8{224, 168, 0, 255}
}
