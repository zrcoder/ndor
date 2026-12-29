package flow

import (
	"fmt"
	"slices"
	"strings"

	rough "github.com/d2lang/rough-go"
	"github.com/firede/limu/scene"
	"github.com/firede/limu/style"
	limusvg "github.com/firede/limu/svg"
	"github.com/zrcoder/ndor/internal/font"
	"github.com/zrcoder/ndor/internal/sketch"
)

// inkSVG writes an item of a flow in the sketch style as the limumygo package draws it: its parts
// filled as limu fills them and stroked in rough ink, its markers inked, its picture and
// label as they are.
func inkSVG(w *limusvg.Writer, it *scene.Item, st style.Style, look style.Look) {
	inkSVGGroup(w, it, st)
	inkSVGParts(w, it, st, look)
	inkSVGEnds(w, it, st)
	w.Picture(it, st)
	w.Label(it, st)
	if link := safeLink(it.Link); link != "" {
		w.Raw(`</a>`)
	}
	w.Raw(`</g>`)
}

// inkSVGGroup opens the item's group, with the classes, opacity, tooltip and link limu writes.
func inkSVGGroup(w *limusvg.Writer, it *scene.Item, st style.Style) {
	w.Raw(`<g class="limu-`)
	w.Raw(inkKinds[it.Kind])
	if it.Role != "" {
		w.Raw(" limu-")
		w.Text(strings.ReplaceAll(string(it.Role), ".", "-"))
	}
	if it.Shape != "" {
		w.Raw(" limu-shape-")
		w.Text(string(it.Shape))
	}
	for _, c := range it.Tags {
		w.Raw(" ")
		w.Text(c)
	}
	for _, c := range it.Class {
		w.Raw(" ")
		w.Text(c)
	}
	w.Raw(`"`)
	if it.ID != "" {
		w.Raw(` data-id="`)
		w.Text(it.ID)
		w.Raw(`"`)
	}
	if o, ok := st.Opacity.Get(); ok && o < 1 {
		w.Raw(` opacity="`)
		w.Num(o)
		w.Raw(`"`)
	}
	w.Raw(`>`)
	if it.Tooltip != "" {
		w.Raw(`<title>`)
		w.Text(it.Tooltip)
		w.Raw(`</title>`)
	}
	if link := safeLink(it.Link); link != "" {
		w.Raw(`<a href="`)
		w.Text(link)
		w.Raw(`">`)
	}
}

// inkKinds are the classes of an item's kind, as the svg package names them.
var inkKinds = [...]string{"item", "node", "group", "edge", "text", "mark"}

// safeLink is the link, if it is relative or of a scheme the options allow, or nothing.
func safeLink(link string) string {
	link = strings.TrimSpace(link)
	for _, r := range link {
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return ""
		}
	}
	schemes := []string{"http", "https", "mailto", "tel"}
	end := strings.IndexAny(link, ":/?#")
	if end <= 0 || link[end] != ':' {
		if strings.HasPrefix(link, "//") || strings.HasPrefix(link, `\\`) {
			return ""
		}
		return link
	}
	scheme := strings.ToLower(link[:end])
	if slices.Contains(schemes, scheme) {
		return link
	}
	return ""
}

// inkSVGParts writes the fill and the hand strokes of an item's outline: a box with the
// style's radius when it is Rounded, or a path, each painted as its Paint says.
func inkSVGParts(w *limusvg.Writer, it *scene.Item, st style.Style, look style.Look) {
	sw := st.StrokeWidth.Or(1)
	for i, part := range it.Parts {
		fill, stroke, fillOpacity := st.Fill, st.Stroke, st.FillOpacity
		switch part.Paint {
		case scene.StrokeOnly:
			fill = style.None
		case scene.FillOnly:
			stroke = style.None
		case scene.Solid:
			fill, fillOpacity = style.Line, style.Num{}
		case scene.Hollow:
			fill, fillOpacity = inkHollow(st), style.Num{}
		case scene.Shade:
			p, _ := look.Shade(it.Author)
			if !look.ThemeOnly && it.Author.Fill.Set() {
				p = p.Alpha(0.6)
			}
			fill, stroke, fillOpacity = p, style.None, style.Num{}
		case scene.Dot:
			fill, stroke, fillOpacity = st.Stroke, style.None, style.Num{}
		}
		radius := 0.0
		if part.Path == nil && part.Rounded {
			radius = max(st.Radius.Or(0), 0)
		}
		inkSVGFill(w, part.Path, part.Box, radius, fill, fillOpacity)
		if stroke.Visible() && sw > 0 {
			inkSVGStroke(w, inkOutline(part.Path, part.Box, radius), sketch.Options(1, inkSeed(it, i)), st, sw, stroke, false)
		}
	}
}

// inkSVGEnds writes the markers at the ends of an edge in the sketch style, as its outline is drawn: a
// marker's filled parts as limu fills them, and its strokes inked.
func inkSVGEnds(w *limusvg.Writer, it *scene.Item, st style.Style) {
	sw := st.StrokeWidth.Or(1)
	for i, m := range it.Ends {
		for _, part := range m.Outline() {
			fill, stroke := st.Stroke, st.Stroke
			switch part.Paint {
			case scene.FillOnly, scene.Solid:
				stroke = style.None
			case scene.StrokeOnly:
				fill = style.None
			case scene.Hollow:
				fill = inkHollow(st)
			}
			inkSVGFill(w, part.Path, part.Box, 0, fill, style.Num{})
			if stroke.Visible() {
				inkSVGStroke(w, inkOutline(part.Path, part.Box, 0), sketch.MarkOptions(inkSeed(it, 1000+i)), st, sw, stroke, true)
			}
		}
	}
}

// inkHollow is the fill of a part painted Hollow: the ground the style gives, or the theme's
// background.
func inkHollow(st style.Style) style.Paint {
	if st.Ground.Visible() {
		return st.Ground
	}
	return style.Bg
}

// inkSVGFill writes a part's fill: a box as a rect, and a path as a path.
func inkSVGFill(w *limusvg.Writer, path *scene.Path, box scene.Rect, radius float64, fill style.Paint, fillOpacity style.Num) {
	if !fill.Visible() {
		return
	}
	if path == nil {
		w.Raw(`<rect x="`)
		w.Num(box.X)
		w.Raw(`" y="`)
		w.Num(box.Y)
		w.Raw(`" width="`)
		w.Num(box.W)
		w.Raw(`" height="`)
		w.Num(box.H)
		w.Raw(`"`)
		if radius > 0 {
			w.Raw(` rx="`)
			w.Num(radius)
			w.Raw(`"`)
		}
	} else {
		w.Raw(`<path d="`)
		w.Path(path)
		w.Raw(`"`)
	}
	w.Raw(` fill="`)
	w.Paint(fill)
	w.Raw(`"`)
	a := w.Opacity(fill)
	if k, ok := fillOpacity.Get(); ok {
		a *= max(0, min(1, k))
	}
	if a < 1 {
		w.Raw(` fill-opacity="`)
		w.Num(a)
		w.Raw(`"`)
	}
	w.Raw(`/>`)
}

// inkSVGStroke writes a rough path over an outline in its color, with the width, the dashes
// and the caps of the edge's style.
func inkSVGStroke(w *limusvg.Writer, outline *scene.Path, opts *rough.Options, st style.Style, sw float64, stroke style.Paint, marker bool) {
	w.Raw(`<path`)
	if marker {
		w.Raw(` class="limu-marker"`)
	}
	w.Raw(` d="`)
	w.Raw(sketch.StrokeData(sketch.Gen.Path(inkSVGData(outline), opts)))
	w.Raw(`" fill="none"`)
	w.Raw(` stroke="`)
	w.Paint(stroke)
	w.Raw(`"`)
	a := w.Opacity(stroke)
	if k, ok := st.StrokeOpacity.Get(); ok {
		a *= max(0, min(1, k))
	}
	if stroke.Visible() && a < 1 {
		w.Raw(` stroke-opacity="`)
		w.Num(a)
		w.Raw(`"`)
	}
	w.Raw(` stroke-width="`)
	w.Num(sw)
	w.Raw(`"`)
	if d := st.Dash.Pattern(); len(d) > 0 {
		w.Raw(` stroke-dasharray="`)
		for i, f := range d {
			if i > 0 {
				w.Raw(` `)
			}
			w.Num(f)
		}
		w.Raw(`"`)
	}
	if st.Cap.Set() {
		w.Raw(` stroke-linecap="`)
		w.Raw(st.Cap.String())
		w.Raw(`"`)
	}
	if st.Join.Set() {
		w.Raw(` stroke-linejoin="`)
		w.Raw(st.Join.String())
		w.Raw(`"`)
	}
	w.Raw(`/>`)
}

// inkSVGData is a path as SVG path data.
func inkSVGData(path *scene.Path) string {
	var b strings.Builder
	path.Each(func(op scene.Op, a []float64) {
		b.WriteByte("MLQCZ"[op])
		for i, f := range a {
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%.2f", f)
		}
	})
	return b.String()
}

// inkOutline is a part's outline: its path, or its box as a round rect.
func inkOutline(path *scene.Path, box scene.Rect, radius float64) *scene.Path {
	if path != nil {
		return path
	}
	return new(scene.Path).RoundRect(box, radius)
}

// inkFont puts the sketch font into a document, after its root element.
func inkFont(svg string) string {
	i := strings.IndexByte(svg, '>')
	if i < 0 {
		return svg
	}
	return svg[:i+1] + font.SketchCSS() + svg[i+1:]
}
