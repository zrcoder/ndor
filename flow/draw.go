package flow

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	flowlib "github.com/zrcoder/ndor/internal/core/flow"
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
	scale = min(scale, 1) // don't blow up small diagrams
	if scale <= 0 {
		return
	}
	ox := r.X + (r.W-d.W*scale)/2
	oy := r.Y + (r.H-d.H*scale)/2
	sx := func(x float32) float32 { return ox + x*scale }
	sy := func(y float32) float32 { return oy + y*scale }

	for _, e := range d.Edges {
		h := e.Head()
		path := &ui.Path{}
		path.MoveTo(sx(h.Tail[0].X), sy(h.Tail[0].Y))
		path.CubeTo(sx(h.Tail[1].X), sy(h.Tail[1].Y), sx(h.Tail[2].X), sy(h.Tail[2].Y), sx(h.Tail[3].X), sy(h.Tail[3].Y))
		if e.Animated {
			phase := float32(math.Mod(float64(p.Now().UnixMilli()), 600)) / 600
			path.Dash(-phase*14*scale, 8*scale, 6*scale)
		}
		p.StrokePath(path, max(1.5*scale, 1), drawEdgeColor)
		drawArrow(p, h, sx, sy)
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

func drawArrow(p *ui.Painter, h flowlib.Head, sx, sy func(float32) float32) {
	path := &ui.Path{}
	path.MoveTo(sx(h.Tip.X), sy(h.Tip.Y))
	path.LineTo(sx(h.Left.X), sy(h.Left.Y))
	path.LineTo(sx(h.Right.X), sy(h.Right.Y))
	path.Close()
	p.FillPath(path, drawEdgeColor)
}

func drawNode(p *ui.Painter, n *flowlib.Node, scale float32, sx, sy func(float32) float32) {
	l := n.Look()
	for _, sp := range n.Paths() {
		path := &ui.Path{}
		for _, c := range sp.Commands {
			switch c.Op {
			case 'M':
				path.MoveTo(sx(c.Args[0]), sy(c.Args[1]))
			case 'L':
				path.LineTo(sx(c.Args[0]), sy(c.Args[1]))
			case 'C':
				path.CubeTo(sx(c.Args[0]), sy(c.Args[1]), sx(c.Args[2]), sy(c.Args[3]), sx(c.Args[4]), sy(c.Args[5]))
			case 'Z':
				path.Close()
			}
		}
		if !sp.StrokeOnly {
			p.FillPath(path, toColor(l.Fill))
		}
		if l.StrokeWidth > 0 {
			p.StrokePath(path, max(l.StrokeWidth*scale, 1), toColor(l.Stroke))
		}
	}

	fs := flowlib.FontSize * scale
	lh := flowlib.LineHeight * scale
	c := n.LabelCenter()
	for i, line := range n.Lines {
		spans := []ui.Span{nodeSpan(line, fs, l)}
		laid := ui.ShapeRichText(spans, s.Of(), 0)
		y := sy(c.Y) + (float32(i)-(float32(len(n.Lines))-1)/2)*lh - laid.Height/2
		p.TextSpans(laid, spans, sx(c.X)-laid.Width/2, y, toColor(l.Font))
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

func toColor(c flowlib.RGBA) s.Color {
	return s.RGBA(c.R, c.G, c.B, float32(c.A)/255)
}
