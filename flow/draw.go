package flow

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	flowlib "github.com/zrcoder/ndor/internal/flow"
)

var (
	drawEdgeColor  = s.RGB(107, 114, 128)
	drawLabelColor = s.RGB(55, 65, 81)
)

// Draw paints the diagram fitted in r, animating dashed edges.
func (d *Diagram) Draw(p *ui.Painter, r ui.Rect) {
	p.Fill(r, s.RGB(255, 255, 255), 0)
	if d.W <= 0 || d.H <= 0 {
		return
	}
	const pad = 16
	scale := min((r.W-2*pad)/d.W, (r.H-2*pad)/d.H)
	if scale <= 0 {
		return
	}
	ox := r.X + (r.W-d.W*scale)/2
	oy := r.Y + (r.H-d.H*scale)/2
	sx := func(x float32) float32 { return ox + x*scale }
	sy := func(y float32) float32 { return oy + y*scale }

	for _, e := range d.Edges {
		path := &ui.Path{}
		path.MoveTo(sx(e.Start.X), sy(e.Start.Y))
		path.CubeTo(sx(e.C1.X), sy(e.C1.Y), sx(e.C2.X), sy(e.C2.Y), sx(e.End.X), sy(e.End.Y))
		if e.Animated {
			phase := float32(math.Mod(float64(p.Now().UnixMilli()), 600)) / 600
			path.Dash(-phase*14*scale, 8*scale, 6*scale)
		}
		p.StrokePath(path, max(1.5*scale, 1), drawEdgeColor)
		drawArrow(p, e, sx, sy)
	}

	for _, n := range d.Nodes {
		drawNode(p, n, scale, sx, sy)
	}

	for _, e := range d.Edges {
		if e.Label == "" {
			continue
		}
		fs := flowlib.LabelSize * scale
		label := ui.ShapeText(e.Label, s.FontSize(fs), 0)
		w, th := label.Width+10*scale, label.Height
		h := max(th, 18*scale)
		cx, cy := sx(e.LabelAt.X), sy(e.LabelAt.Y)
		p.Fill(ui.Rect{X: cx - w/2, Y: cy - h/2, W: w, H: h}, s.RGB(255, 255, 255), 3*scale)
		p.Text(label, cx-w/2+5*scale, cy-h/2+(h-th)/2, drawLabelColor)
	}

	if d.Animated {
		p.AnimationFrame()
	}
}

func drawArrow(p *ui.Painter, e *flowlib.Edge, sx, sy func(float32) float32) {
	tip, left, right := e.Arrow()
	path := &ui.Path{}
	path.MoveTo(sx(tip.X), sy(tip.Y))
	path.LineTo(sx(left.X), sy(left.Y))
	path.LineTo(sx(right.X), sy(right.Y))
	path.Close()
	p.FillPath(path, drawEdgeColor)
}

func drawNode(p *ui.Painter, n *flowlib.Node, scale float32, sx, sy func(float32) float32) {
	l := n.Look()
	box := ui.Rect{X: sx(n.X), Y: sy(n.Y), W: n.W * scale, H: n.H * scale}
	path := shapePath(n, box, l.Radius)
	p.FillPath(path, toColor(l.Fill))
	if l.StrokeWidth > 0 {
		p.StrokePath(path, max(l.StrokeWidth*scale, 1), toColor(l.Stroke))
	}

	fs := flowlib.FontSize * scale
	lh := flowlib.LineHeight * scale
	cy := box.Y + box.H/2
	for i, line := range n.Lines {
		spans := []ui.Span{nodeSpan(line, fs, l)}
		laid := ui.ShapeRichText(spans, s.Of(), 0)
		y := cy + (float32(i)-(float32(len(n.Lines))-1)/2)*lh - laid.Height/2
		p.TextSpans(laid, spans, box.X+box.W/2-laid.Width/2, y, toColor(l.Font))
	}
}

// nodeSpan carries a node label's font weight, slant and color.
func nodeSpan(text string, size float32, l flowlib.Look) ui.Span {
	attrs := []s.Attr{s.FontSize(size), s.TextColor(toColor(l.Font))}
	if l.Bold {
		attrs = append(attrs, s.FontWeight(s.Bold))
	}
	if l.Italic {
		attrs = append(attrs, s.Italic(true))
	}
	return ui.Span{Text: text, Style: s.Of(attrs...)}
}

func shapePath(n *flowlib.Node, box ui.Rect, radius float32) *ui.Path {
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	path := &ui.Path{}
	switch n.Kind() {
	case "diamond":
		path.MoveTo(cx, box.Y)
		path.LineTo(box.X+box.W, cy)
		path.LineTo(cx, box.Y+box.H)
		path.LineTo(box.X, cy)
		path.Close()
	case "circle", "oval":
		ellipse(path, cx, cy, box.W/2, box.H/2)
	case "hexagon":
		inset := box.W * 0.22
		path.MoveTo(box.X+inset, box.Y)
		path.LineTo(box.X+box.W-inset, box.Y)
		path.LineTo(box.X+box.W, cy)
		path.LineTo(box.X+box.W-inset, box.Y+box.H)
		path.LineTo(box.X+inset, box.Y+box.H)
		path.LineTo(box.X, cy)
		path.Close()
	default:
		roundRect(path, box, radius*box.W/n.W)
	}
	return path
}

func roundRect(p *ui.Path, r ui.Rect, radius float32) {
	radius = min(radius, min(r.W, r.H)/2)
	if radius <= 0 {
		p.MoveTo(r.X, r.Y).LineTo(r.X+r.W, r.Y).LineTo(r.X+r.W, r.Y+r.H).LineTo(r.X, r.Y+r.H).Close()
		return
	}
	k := radius * 0.5522848
	p.MoveTo(r.X+radius, r.Y)
	p.LineTo(r.X+r.W-radius, r.Y)
	p.CubeTo(r.X+r.W-radius+k, r.Y, r.X+r.W, r.Y+radius-k, r.X+r.W, r.Y+radius)
	p.LineTo(r.X+r.W, r.Y+r.H-radius)
	p.CubeTo(r.X+r.W, r.Y+r.H-radius+k, r.X+r.W-radius+k, r.Y+r.H, r.X+r.W-radius, r.Y+r.H)
	p.LineTo(r.X+radius, r.Y+r.H)
	p.CubeTo(r.X+radius-k, r.Y+r.H, r.X, r.Y+r.H-radius+k, r.X, r.Y+r.H-radius)
	p.LineTo(r.X, r.Y+radius)
	p.CubeTo(r.X, r.Y+radius-k, r.X+radius-k, r.Y, r.X+radius, r.Y)
	p.Close()
}

func ellipse(p *ui.Path, cx, cy, rx, ry float32) {
	k := float32(0.5522848)
	p.MoveTo(cx, cy-ry)
	p.CubeTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	p.CubeTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	p.CubeTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	p.CubeTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	p.Close()
}

func toColor(c flowlib.RGBA) s.Color {
	return s.RGBA(c.R, c.G, c.B, float32(c.A)/255)
}
