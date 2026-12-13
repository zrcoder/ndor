package flow

// Shape geometry lives here once, in node coordinates, so the SVG export and
// the canvas preview draw the same outlines.

// PathCommand is one SVG-style path command.
type PathCommand struct {
	Op   byte // 'M', 'L', 'C' or 'Z'
	Args [6]float32
}

// ShapePath is one outline of a node. StrokeOnly paths (inner arcs, folds)
// are drawn without fill.
type ShapePath struct {
	Commands   []PathCommand
	StrokeOnly bool
}

type pathBuilder struct{ cmds []PathCommand }

func (b *pathBuilder) M(x, y float32) { b.cmds = append(b.cmds, PathCommand{'M', [6]float32{x, y}}) }
func (b *pathBuilder) L(x, y float32) { b.cmds = append(b.cmds, PathCommand{'L', [6]float32{x, y}}) }
func (b *pathBuilder) C(x1, y1, x2, y2, x, y float32) {
	b.cmds = append(b.cmds, PathCommand{'C', [6]float32{x1, y1, x2, y2, x, y}})
}
func (b *pathBuilder) Z() { b.cmds = append(b.cmds, PathCommand{'Z', [6]float32{}}) }

// Paths returns the node's outlines in absolute coordinates.
func (n *Node) Paths() []ShapePath {
	x, y, w, h := n.X, n.Y, n.W, n.H
	cx, cy := x+w/2, y+h/2
	var out []ShapePath
	one := func(build func(*pathBuilder)) ShapePath {
		b := &pathBuilder{}
		build(b)
		return ShapePath{Commands: b.cmds}
	}
	line := func(build func(*pathBuilder)) {
		out = append(out, ShapePath{Commands: one(build).Commands, StrokeOnly: true})
	}

	switch n.Kind() {
	case "diamond":
		out = append(out, one(func(b *pathBuilder) {
			b.M(cx, y)
			b.L(x+w, cy)
			b.L(cx, y+h)
			b.L(x, cy)
			b.Z()
		}))
	case "circle", "oval":
		b := &pathBuilder{}
		const k = float32(0.5522848)
		rx, ry := w/2, h/2
		b.M(cx, cy-ry)
		b.C(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
		b.C(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
		b.C(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
		b.C(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
		b.Z()
		out = append(out, ShapePath{Commands: b.cmds})
	case "hexagon":
		inset := w * 0.22
		out = append(out, one(func(b *pathBuilder) {
			b.M(x+inset, y)
			b.L(x+w-inset, y)
			b.L(x+w, cy)
			b.L(x+w-inset, y+h)
			b.L(x+inset, y+h)
			b.L(x, cy)
			b.Z()
		}))
	case "parallelogram":
		ww := min(float32(26), w/2)
		out = append(out, one(func(b *pathBuilder) {
			b.M(x+ww, y)
			b.L(x+w, y)
			b.L(x+w-ww, y+h)
			b.L(x, y+h)
			b.Z()
		}))
	case "step":
		wedge := min(float32(35), w/2)
		out = append(out, one(func(b *pathBuilder) {
			b.M(x, y)
			b.L(x+w-wedge, y)
			b.L(x+w, cy)
			b.L(x+w-wedge, y+h)
			b.L(x, y+h)
			b.L(x+wedge, cy)
			b.Z()
		}))
	case "document":
		bottom := y + h - 12
		out = append(out, one(func(b *pathBuilder) {
			b.M(x, y)
			b.L(x+w, y)
			b.L(x+w, bottom)
			b.C(x+w*5/6, bottom+8, x+w*2/3, bottom+8, x+w/2, bottom)
			b.C(x+w/3, bottom-8, x+w/6, bottom-8, x, bottom)
			b.Z()
		}))
	case "cylinder":
		ah := min(float32(24), h/2)
		out = append(out, one(func(b *pathBuilder) {
			b.M(x, y+ah)
			b.C(x, y, x+w*0.45, y, x+w/2, y)
			b.C(x+w*0.55, y, x+w, y, x+w, y+ah)
			b.L(x+w, y+h-ah)
			b.C(x+w, y+h, x+w*0.55, y+h, x+w/2, y+h)
			b.C(x+w*0.45, y+h, x, y+h, x, y+h-ah)
			b.Z()
		}))
		line(func(b *pathBuilder) {
			b.M(x, y+ah)
			b.C(x, y+2*ah, x+w*0.45, y+2*ah, x+w/2, y+2*ah)
			b.C(x+w*0.55, y+2*ah, x+w, y+2*ah, x+w, y+ah)
		})
	case "queue":
		aw := min(float32(24), w/2)
		out = append(out, one(func(b *pathBuilder) {
			b.M(x+aw, y)
			b.L(x+w-aw, y)
			b.C(x+w, y, x+w, y+h*0.45, x+w, cy)
			b.C(x+w, y+h*0.55, x+w, y+h, x+w-aw, y+h)
			b.L(x+aw, y+h)
			b.C(x, y+h, x, y+h*0.55, x, cy)
			b.C(x, y+h*0.45, x, y, x+aw, y)
			b.Z()
		}))
		line(func(b *pathBuilder) {
			b.M(x+w-aw, y)
			b.C(x+w-2*aw, y, x+w-2*aw, y+h*0.45, x+w-2*aw, cy)
			b.C(x+w-2*aw, y+h*0.55, x+w-2*aw, y+h, x+w-aw, y+h)
		})
	case "stored_data":
		ww := min(float32(15), w/2)
		out = append(out, one(func(b *pathBuilder) {
			b.M(x+ww, y)
			b.L(x+w-ww, y)
			b.C(x+w-ww*0.27, y, x+w-ww, y+h*0.27, x+w-ww, cy)
			b.C(x+w-ww, y+h*0.73, x+w-ww*0.27, y+h, x+w, y+h)
			b.L(x+ww, y+h)
			b.C(x+ww*0.73, y+h, x, y+h*0.73, x, cy)
			b.C(x, y+h*0.27, x+ww*0.73, y, x+ww, y)
			b.Z()
		}))
	case "package":
		tw, th := packageTop(w, h)
		out = append(out, one(func(b *pathBuilder) {
			b.M(x, y)
			b.L(x+tw, y)
			b.L(x+tw, y+th)
			b.L(x+w, y+th)
			b.L(x+w, y+h)
			b.L(x, y+h)
			b.Z()
		}))
	case "callout":
		tw := min(float32(30), w/2)
		th := min(float32(45), h/2)
		out = append(out, one(func(b *pathBuilder) {
			b.M(x, y)
			b.L(x, y+h-th)
			b.L(cx, y+h-th)
			b.L(cx, y+h)
			b.L(cx+tw, y+h-th)
			b.L(x+w, y+h-th)
			b.L(x+w, y)
			b.Z()
		}))
	case "page":
		fold := min(float32(20), w/4)
		out = append(out, one(func(b *pathBuilder) {
			b.M(x, y)
			b.L(x+w-fold, y)
			b.L(x+w, y+fold)
			b.L(x+w, y+h)
			b.L(x, y+h)
			b.Z()
		}))
		line(func(b *pathBuilder) {
			b.M(x+w-fold, y)
			b.L(x+w-fold, y+fold)
			b.L(x+w, y+fold)
		})
	case "person":
		fh := h - 20
		fw := fh * 68.3 / 77.4
		if fw > w {
			fw = w
			fh = fw * 77.4 / 68.3
		}
		out = append(out, unitPath(personShape, x+(w-fw)/2, y, fw, fh))
	case "cloud":
		out = append(out, unitPath(cloudShape, x, y, w, h))
	default:
		r := min(n.Look().Radius, min(w, h)/2)
		if r <= 0 {
			out = append(out, one(func(b *pathBuilder) {
				b.M(x, y)
				b.L(x+w, y)
				b.L(x+w, y+h)
				b.L(x, y+h)
				b.Z()
			}))
			break
		}
		k := r * 0.5522848
		out = append(out, one(func(b *pathBuilder) {
			b.M(x+r, y)
			b.L(x+w-r, y)
			b.C(x+w-r+k, y, x+w, y+r-k, x+w, y+r)
			b.L(x+w, y+h-r)
			b.C(x+w, y+h-r+k, x+w-r+k, y+h, x+w-r, y+h)
			b.L(x+r, y+h)
			b.C(x+r-k, y+h, x, y+h-r+k, x, y+h-r)
			b.L(x, y+r)
			b.C(x, y+r-k, x+r-k, y, x+r, y)
			b.Z()
		}))
	}
	return out
}

// LabelCenter is where the node's text block is centered; shapes with a tab,
// tip or figure shift it.
func (n *Node) LabelCenter() Point {
	cx, cy := n.X+n.W/2, n.Y+n.H/2
	switch n.Kind() {
	case "queue":
		cx -= min(float32(24), n.W/2) / 2
	case "callout":
		cy = n.Y + (n.H-min(float32(45), n.H/2))/2
	case "cylinder":
		cy = n.Y + n.H/2 + min(float32(24), n.H/2)/2
	case "package":
		_, th := packageTop(n.W, n.H)
		cy = n.Y + (n.H+th)/2
	case "document":
		cy -= 4
	case "person":
		cy = n.Y + n.H - 9 - float32(len(n.Lines)-1)*LineHeight/2
	}
	return Point{cx, cy}
}

// attachSpan returns the fraction range of a border that lies on the drawn
// outline. Curved or slanted borders only accept their center point, so edge
// arrows never float beside a diamond or a circle.
func (n *Node) attachSpan(s side) (lo, hi float32) {
	w, h := n.W, n.H
	switch n.Kind() {
	case "rectangle", "square":
		// keep off the rounded corners so tips still touch the drawn border
		if r := min(n.Look().Radius, min(w, h)/2); r > 0 {
			if s == sideTop || s == sideBottom {
				return r / w, 1 - r/w
			}
			return r / h, 1 - r/h
		}
		return 0, 1
	case "page":
		fold := min(float32(20), w/4)
		switch s {
		case sideTop:
			return 0, 1 - fold/w
		case sideRight:
			return fold / h, 1
		}
		return 0, 1
	case "document":
		if s == sideLeft || s == sideRight {
			return 0, 1 - 12/h
		}
		if s != sideBottom {
			return 0, 1
		}
	case "package":
		tw, th := packageTop(w, h)
		if s == sideTop {
			// the tab covers the left of the top border; the rest is the body top
			return tw / w, 1
		}
		if s == sideRight {
			// the right border starts below the body top
			return th / h, 1
		}
		return 0, 1
	case "callout":
		if s == sideLeft || s == sideRight {
			th := min(float32(45), h/2) / h
			return 0, 1 - th
		}
		if s != sideBottom {
			return 0, 1
		}
	case "cylinder":
		if s == sideLeft || s == sideRight {
			ah := min(24, h/2) / h
			return ah, 1 - ah
		}
	case "parallelogram":
		ww := min(float32(26), w/2) / w
		if s == sideTop {
			return ww, 1
		}
		if s == sideBottom {
			return 0, 1 - ww
		}
	case "queue":
		if s == sideTop || s == sideBottom {
			aw := min(24, w/2) / w
			return aw, 1 - aw
		}
	case "step":
		if s == sideTop || s == sideBottom {
			return 0, 1 - min(35, w/2)/w
		}
	case "stored_data":
		if s == sideTop || s == sideBottom {
			ww := min(15, w/2) / w
			return ww, 1 - ww
		}
	case "hexagon":
		if s == sideTop || s == sideBottom {
			return 0.22, 0.78
		}
	}
	return 0.5, 0.5
}

// packageTop is the tab size at the top-left of a package shape.
func packageTop(w, h float32) (tw, th float32) {
	tw = w / 2
	if w >= 100 {
		tw = min(150, max(50, tw))
	}
	return tw, min(55, h*0.2)
}

func unitPath(s unitShape, x, y, w, h float32) ShapePath {
	b := &pathBuilder{}
	b.M(x+s.start[0]*w, y+s.start[1]*h)
	for _, c := range s.curves {
		b.C(x+c[0]*w, y+c[1]*h, x+c[2]*w, y+c[3]*h, x+c[4]*w, y+c[5]*h)
	}
	b.Z()
	return ShapePath{Commands: b.cmds}
}

// unitCurve is one cubic segment in [0,1] shape coordinates.
type unitCurve [6]float32

// unitShape is a path scaled to a node's box, ported from d2's geometry.
type unitShape struct {
	start  [2]float32
	curves []unitCurve
}

var personShape = unitShape{
	start: [2]float32{1, 1},
	curves: []unitCurve{
		{0.667, 1, 0.333, 1, 0, 1},
		{0, 0.995, 0, 0.991, 0, 0.986},
		{0, 0.815, 0.110, 0.661, 0.283, 0.588},
		{0.187, 0.528, 0.130, 0.432, 0.130, 0.326},
		{0.130, 0.146, 0.296, 0, 0.499, 0},
		{0.703, 0, 0.868, 0.146, 0.868, 0.326},
		{0.868, 0.432, 0.813, 0.527, 0.716, 0.589},
		{0.889, 0.663, 0.999, 0.817, 0.999, 0.987},
		{0.999, 0.991, 0.999, 0.996, 0.999, 1},
		{0.999, 1, 1, 1, 1, 1},
	},
}

var cloudShape = unitShape{
	start: [2]float32{0.165, 0.350},
	curves: []unitCurve{
		{0.165, 0.360, 0.159, 0.371, 0.152, 0.371},
		{0.067, 0.384, 0, 0.520, 0, 0.684},
		{0, 0.859, 0.075, 1, 0.170, 1},
		{0.385, 1, 0.600, 1, 0.815, 1},
		{0.916, 1, 1, 0.849, 1, 0.666},
		{1, 0.490, 0.923, 0.344, 0.826, 0.334},
		{0.820, 0.334, 0.813, 0.326, 0.811, 0.312},
		{0.790, 0.134, 0.690, 0.002, 0.573, 0.002},
		{0.497, 0.002, 0.428, 0.057, 0.385, 0.145},
		{0.380, 0.156, 0.372, 0.158, 0.367, 0.156},
		{0.350, 0.145, 0.332, 0.140, 0.312, 0.140},
		{0.235, 0.137, 0.172, 0.230, 0.165, 0.350},
	},
}
