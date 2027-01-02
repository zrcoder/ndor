package ndor

import "github.com/egoist/mygo/ui"

// animStep is one reveal step of a drawing: either a whole draw op, or the
// first cmds commands of a stroke path.
type animStep struct {
	op   int
	cmds int
}

// Steps returns the number of animation steps of the drawing. Zero means
// there is nothing to animate.
func (d *Drawing) Steps() int {
	return len(d.animPlan())
}

// RenderSteps draws the content scaled into r like Render, but reveals only
// the first n steps. n <= 0 shows just the background; n >= Steps draws the
// whole drawing.
func (d *Drawing) RenderSteps(p *ui.Painter, r ui.Rect, n int) {
	b := d.Bounds()
	if b.W <= 0 || b.H <= 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	scale := min(r.W/b.W, r.H/b.H, 1)
	tf := renderXform{
		dx:    r.X + (r.W-b.W*scale)/2 - b.X*scale,
		dy:    r.Y + (r.H-b.H*scale)/2 - b.Y*scale,
		scale: scale,
	}
	start, bg, hasBG := d.renderPlan()
	steps := d.animPlan()
	p.Clip(r, 0, func() {
		if hasBG {
			p.Fill(ui.Rect{X: tf.x(b.X), Y: tf.y(b.Y), W: b.W * scale, H: b.H * scale}, bg, 0)
		}
		if n <= 0 {
			return
		}
		if n >= len(steps) {
			replay(p, d.ops, start, tf)
			return
		}
		last := steps[n-1]
		ops := make([]drawOp, last.op+1)
		copy(ops, d.ops[:last.op])
		switch o := d.ops[last.op].(type) {
		case strokeOp:
			if last.cmds > 0 && last.cmds < len(o.path.cmds) {
				o.path.cmds = append([]pathCmd(nil), o.path.cmds[:last.cmds]...)
			}
			ops[last.op] = o
		case fillOp:
			if last.cmds > 0 && last.cmds < len(o.path.cmds) {
				o.path.cmds = append([]pathCmd(nil), o.path.cmds[:last.cmds]...)
			}
			ops[last.op] = o
		default:
			ops[last.op] = d.ops[last.op]
		}
		replay(p, ops, start, tf)
	})
}

// animPlan lists the steps after the last clear in drawing order. Clip and
// clear ops take no time; strokes and fills grow command by command; text and
// other ops appear at once.
func (d *Drawing) animPlan() []animStep {
	start, _, _ := d.renderPlan()
	var steps []animStep
	addPath := func(i int, p path) {
		n := len(p.cmds)
		begin := 1
		if n > 1 && p.cmds[0].op == 0 {
			begin = 2
		}
		for k := begin; k <= n; k++ {
			steps = append(steps, animStep{op: i, cmds: k})
		}
	}
	for i := start; i < len(d.ops); i++ {
		switch o := d.ops[i].(type) {
		case clipOp, clearOp:
		case strokeOp:
			addPath(i, o.path)
		case fillOp:
			addPath(i, o.path)
		default:
			steps = append(steps, animStep{op: i})
		}
	}
	return steps
}
