package ndor

import "math"

type sketchPoint [2]float32

type sketchSubpath struct {
	pts    []sketchPoint
	closed bool
}

// sketchRng is a small deterministic generator, so a drawing wobbles the same
// way every time and SVG export matches what the GUI paints.
type sketchRng uint32

func newSketchRng(seed uint32) sketchRng {
	return sketchRng(seed*2654435761 + 2166136261)
}

func (r *sketchRng) next() float32 {
	x := uint32(*r)
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	*r = sketchRng(x)
	return float32(int32(x)) / float32(1<<31)
}

func sketchAmplitude(width float32) float32 {
	return max(1.5, min(width*0.6, 6))
}

// flattenSketch turns path commands into subpaths of points, sampling curves.
func flattenSketch(p path) []sketchSubpath {
	var subs []sketchSubpath
	var cur []sketchPoint
	flush := func(closed bool) {
		if len(cur) > 0 {
			subs = append(subs, sketchSubpath{pts: cur, closed: closed})
			cur = nil
		}
	}
	for _, c := range p.cmds {
		switch c.op {
		case 0:
			flush(false)
			cur = []sketchPoint{c.pts[0]}
		case 1:
			cur = append(cur, c.pts[0])
		case 2:
			if len(cur) == 0 {
				cur = []sketchPoint{c.pts[0]}
			}
			a, b, e := cur[len(cur)-1], c.pts[0], c.pts[1]
			for i := 1; i <= 12; i++ {
				t := float32(i) / 12
				u := 1 - t
				cur = append(cur, sketchPoint{
					u*u*a[0] + 2*u*t*b[0] + t*t*e[0],
					u*u*a[1] + 2*u*t*b[1] + t*t*e[1],
				})
			}
		case 3:
			if len(cur) == 0 {
				cur = []sketchPoint{c.pts[0]}
			}
			a, b, c2, e := cur[len(cur)-1], c.pts[0], c.pts[1], c.pts[2]
			for i := 1; i <= 16; i++ {
				t := float32(i) / 16
				u := 1 - t
				cur = append(cur, sketchPoint{
					u*u*u*a[0] + 3*u*u*t*b[0] + 3*u*t*t*c2[0] + t*t*t*e[0],
					u*u*u*a[1] + 3*u*u*t*b[1] + 3*u*t*t*c2[1] + t*t*t*e[1],
				})
			}
		case 4:
			flush(true)
		}
	}
	flush(false)
	return subs
}

func resampleSketch(pts []sketchPoint, step float32) []sketchPoint {
	out := []sketchPoint{pts[0]}
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		d := float32(math.Hypot(float64(b[0]-a[0]), float64(b[1]-a[1])))
		n := max(1, int(math.Ceil(float64(d/step))))
		for j := 1; j <= n; j++ {
			t := float32(j) / float32(n)
			out = append(out, sketchPoint{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t})
		}
	}
	return out
}

// handDrawn redraws p as a slightly wandering ink line, like a pen following
// the shape rather than a ruler. Endpoints stay put so subpaths still join.
func handDrawn(p path, seed int, width float32) path {
	amp := sketchAmplitude(width)
	r := newSketchRng(uint32(seed))
	var out path
	for _, sub := range flattenSketch(p) {
		pts := resampleSketch(sub.pts, max(8, amp*4))
		if len(pts) < 2 {
			continue
		}
		phase := float32(r.next()) * math.Pi
		freq := 0.018 + 0.006*float32(r.next())
		var outPath []sketchPoint
		var d float32
		for i, q := range pts {
			var off float32
			if i > 0 {
				d += float32(math.Hypot(float64(q[0]-pts[i-1][0]), float64(q[1]-pts[i-1][1])))
			}
			// Keep the two ends of a closed line on the same spot.
			if i > 0 && i < len(pts)-1 {
				a, b := pts[i-1], pts[i+1]
				dx, dy := b[0]-a[0], b[1]-a[1]
				if l := float32(math.Hypot(float64(dx), float64(dy))); l > 0 {
					wave := float32(math.Sin(float64(d*freq + phase)))
					off = amp * (0.7*wave + 0.3*r.next())
					q[0], q[1] = q[0]-dy/l*off, q[1]+dx/l*off
				}
			}
			outPath = append(outPath, q)
		}
		out.MoveTo(outPath[0][0], outPath[0][1])
		for _, q := range outPath[1:] {
			out.LineTo(q[0], q[1])
		}
		if sub.closed {
			out.Close()
		}
	}
	return out
}
