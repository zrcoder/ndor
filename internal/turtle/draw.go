package turtle

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"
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
			bg = ui.RGB(248, 250, 252)
		}
		painter.Fill(r, bg, 0)
		light = isLight(bg)
	}

	// Grid lines darken with distance from the origin; the axes are strongest.
	gridColor := func(k int) ui.Color {
		base := uint8(0)
		if !light {
			base = 255
		}
		switch {
		case k == 0:
			return ui.RGBA(base, base, base, 0.28)
		case k%5 == 0:
			return ui.RGBA(base, base, base, 0.16)
		}
		return ui.RGBA(base, base, base, 0.08)
	}

	strokeGrid := func(x0, y0, x1, y1 float32, col ui.Color) {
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

	strokeSeg := func(s seg) {
		if len(s.pts) < 2 {
			return
		}
		ln := ui.Path{}
		ln.MoveTo(sx(s.pts[0]), sy(s.pts[0]))
		for _, q := range s.pts[1:] {
			ln.LineTo(sx(q), sy(q))
		}
		painter.StrokePath(&ln, s.width, ui.Color{R: s.color[0], G: s.color[1], B: s.color[2], A: s.color[3]})
	}
	// The planned path shows as a faint dashed guide until the code runs.
	if len(p.ghost) > 0 {
		base := uint8(0)
		if !light {
			base = 255
		}
		for _, s := range p.ghost {
			if len(s.pts) < 2 {
				continue
			}
			ln := ui.Path{}
			ln.MoveTo(sx(s.pts[0]), sy(s.pts[0]))
			for _, q := range s.pts[1:] {
				ln.LineTo(sx(q), sy(q))
			}
			ln.Dash(0, 5, 5)
			painter.StrokePath(&ln, 1.5, ui.RGBA(base, base, base, 0.3))
		}
	}
	for _, s := range p.state.segments {
		strokeSeg(s)
	}
	if len(p.state.cur) > 0 {
		strokeSeg(seg{pts: p.state.cur, color: p.state.penColor, width: p.state.penWidth})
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
	fill, outline := ui.RGB(170, 175, 180), ui.RGB(110, 115, 120)
	if collected {
		fill, outline = ui.RGB(255, 205, 60), ui.RGB(180, 130, 20)
	}
	p.FillPath(&path, fill)
	p.StrokePath(&path, 1.5, outline)
}

// drawObstacles draws every obstacle as a fixed-size tree; all of them block.
func drawObstacles(p *ui.Painter, obstacles []Obstacle, cx, cy, scale float32) {
	for _, o := range obstacles {
		x, y := cx+o.X*cell*scale, cy-(o.Y+obstacleH)*cell*scale
		w, h := obstacleW*cell*scale, obstacleH*cell*scale
		p.Fill(ui.Rect{X: x + w*0.38, Y: y + h*0.5, W: w * 0.24, H: h * 0.5}, ui.RGB(140, 100, 60), 2)
		path := ui.Path{}
		path.Circle(x+w/2, y+h*0.45, min(w, h)*0.42)
		p.FillPath(&path, ui.RGB(60, 160, 80))
		p.StrokePath(&path, 1.5, ui.RGB(35, 110, 55))
	}
}

func parseCSSColor(s string) (ui.Color, bool) {
	if len(s) < 4 || s[0] != '#' {
		return ui.Color{}, false
	}
	switch len(s) {
	case 4:
		v := make([]uint64, 3)
		for i := range v {
			n, err := strconv.ParseUint(s[i+1:i+2], 16, 8)
			if err != nil {
				return ui.Color{}, false
			}
			v[i] = n * 17
		}
		return ui.Color{R: uint8(v[0]), G: uint8(v[1]), B: uint8(v[2]), A: 255}, true
	case 7, 9:
		n, err := strconv.ParseUint(s[1:], 16, 32)
		if err != nil {
			return ui.Color{}, false
		}
		if len(s) == 7 {
			return ui.Color{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 255}, true
		}
		return ui.Color{R: uint8(n >> 24), G: uint8(n >> 16), B: uint8(n >> 8), A: uint8(n)}, true
	}
	return ui.Color{}, false
}

func isLight(c ui.Color) bool {
	return int(c.R)*299+int(c.G)*587+int(c.B)*114 > 150000
}

// levelPenColor is the default pen color: golden yellow.
func levelPenColor() [4]uint8 {
	return [4]uint8{224, 168, 0, 255}
}

const gopherDrawSize = 35

// drawGopher draws the gopher sprite at (x, y) rotated by angle.
func drawGopher(p *ui.Painter, sprite *ui.Bitmap, x, y, angle float32) {
	// ui.Rotation is clockwise in screen space; turtle angle is math space (+Y up, 0 right).
	// The gopher faces up by default, so screen rotation is 90 - angle.
	screenAngle := 90 - angle

	p.Transform(ui.Rotation(screenAngle), x, y, func() {
		dst := ui.Rect{X: x - gopherDrawSize/2, Y: y - gopherDrawSize/2, W: gopherDrawSize, H: gopherDrawSize}
		p.ImageRegion(sprite, ui.Rect{}, dst, ui.ImageOptions{})
	})
}
