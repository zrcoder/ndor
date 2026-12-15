package flow

import (
	"math"
	"testing"
)

// TestAttachPointsOnOutline guards the promise that arrow tips touch the drawn
// border, not the bounding box, for every shape.
func TestAttachPointsOnOutline(t *testing.T) {
	// person and cloud are drawn as figures with their label below or inside;
	// their edges use the box border like d2 does.
	shapes := []string{
		"rectangle", "square", "page", "parallelogram", "document",
		"cylinder", "queue", "package", "step", "callout", "stored_data",
		"diamond", "oval", "circle", "hexagon",
	}
	for _, shape := range shapes {
		n := &Node{Label: "标签", Shape: shape}
		n.measure()
		pts := outlinePoints(n.Paths())
		for s := sideTop; s <= sideRight; s++ {
			lo, hi := n.attachSpan(s)
			for i := 1; i <= 5; i++ {
				f := lo + (hi-lo)*float32(i)/6
				p := sidePoint(n, s, f)
				if d := distToOutline(pts, p); d > 1.5 {
					t.Errorf("%s side %d f=%.2f: point %v is %.1f away from the outline", shape, s, f, p, d)
				}
			}
		}
	}
}

func outlinePoints(paths []ShapePath) []Point {
	var out []Point
	for _, sp := range paths {
		var cur, start Point
		for _, c := range sp.Commands {
			switch c.Op {
			case 'M':
				cur = Point{c.Args[0], c.Args[1]}
				start = cur
				out = append(out, cur)
			case 'L':
				cur = Point{c.Args[0], c.Args[1]}
				out = append(out, cur)
			case 'C':
				p1, p2, p3 := Point{c.Args[0], c.Args[1]}, Point{c.Args[2], c.Args[3]}, Point{c.Args[4], c.Args[5]}
				const steps = 24
				for k := 1; k <= steps; k++ {
					out = append(out, cubicPoint(cur, p1, p2, p3, float32(k)/steps))
				}
				cur = p3
			case 'Z':
				out = append(out, start)
				cur = start
			}
		}
	}
	return out
}

func distToOutline(pts []Point, p Point) float32 {
	best := float32(math.MaxFloat32)
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		dx, dy := b.X-a.X, b.Y-a.Y
		u := float32(0)
		if l2 := dx*dx + dy*dy; l2 > 0 {
			u = min(max(((p.X-a.X)*dx+(p.Y-a.Y)*dy)/l2, 0), 1)
		}
		q := Point{a.X + u*dx, a.Y + u*dy}
		best = min(best, float32(math.Hypot(float64(p.X-q.X), float64(p.Y-q.Y))))
	}
	return best
}

func TestSideOfPrefersLayoutAxis(t *testing.T) {
	Reset()
	Global.Direction("right")
	a := Global.NewNode("A")
	b := Global.NewNode("B")
	c := Global.NewNode("C")
	Global.Connect(a, c, "")
	Global.Connect(b, c, "")
	d := Build(Global)
	for _, e := range d.Edges {
		fs, ts := e.sideOf(d.dir)
		if fs != sideRight || ts != sideLeft {
			t.Fatalf("dir right: got sides %v->%v, want right->left", fs, ts)
		}
	}
}
