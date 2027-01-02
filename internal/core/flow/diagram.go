package flow

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/firede/limu/limumygo"
	"github.com/firede/limu/scene"
	"github.com/firede/limu/style"
	limusvg "github.com/firede/limu/svg"
	"github.com/zrcoder/ndor/internal/font"
	"github.com/zrcoder/ndor/internal/sketch"
)

// Diagram is a laid out flow.
type Diagram struct {
	Scene *scene.Scene
	// Fonts are the fonts the scene was measured in, which it is drawn in.
	Fonts *limumygo.Fonts
}

// SVG returns the diagram as a standalone SVG document, drawn in the sketch style when it is.
func (d *Diagram) SVG(sketchFlag ...bool) []byte {
	if d == nil || d.Scene == nil {
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	}
	o := &limusvg.Options{
		Look:       style.Look{Theme: style.Kohu()},
		IconMarkup: iconMarkup,
		MonoFamily: "monospace",
	}
	sketchMode := len(sketchFlag) > 0 && sketchFlag[0]
	if sketchMode {
		o.FontFamily = font.Sketch()
		look := o.Look
		o.Draw = func(w *limusvg.Writer, it *scene.Item, st style.Style, next func()) {
			inkSVG(w, it, st, look)
		}
	}
	svg := limusvg.Render(d.Scene, o)
	if sketchMode {
		// The font goes into the document, so that a machine without it shows the labels
		// as they are drawn here.
		svg = inkFont(svg)
	}
	return []byte(svg)
}

func (d *Diagram) View() ui.Element {
	if d == nil || d.Scene == nil {
		return ui.Box()
	}
	return limumygo.View(d.Scene, d.options()).Element()
}

// Steps returns the number of animation steps of the diagram: one per drawn
// item, in the order the scene paints them.
func (d *Diagram) Steps() int {
	if d == nil || d.Scene == nil {
		return 0
	}
	look := style.Look{Theme: style.Kohu()}
	n := 0
	for i := range d.Scene.Items {
		if look.Draws(string(d.Scene.Items[i].Role)) {
			n++
		}
	}
	return n
}

// Paint draws the scene centered in r, revealing only the first limit items.
// A negative limit draws the whole diagram.
func (d *Diagram) Paint(p *ui.Painter, r ui.Rect, limit int) {
	if d == nil || d.Scene == nil {
		return
	}
	o := d.options()
	if limit >= 0 {
		shown := 0
		draw := o.Draw
		o.Draw = func(pp *limumygo.Painter, it *scene.Item, st style.Resolved, next func()) {
			i := shown
			shown++
			if i >= limit {
				return
			}
			if draw != nil {
				draw(pp, it, st, next)
				return
			}
			next()
		}
	}
	p.Clip(r, 0, func() {
		w, h := float32(d.Scene.Width), float32(d.Scene.Height)
		x := r.X + max((r.W-w)/2, 0)
		y := r.Y + max((r.H-h)/2, 0)
		limumygo.Paint(p, d.Scene, x, y, o)
	})
}

func (d *Diagram) options() *limumygo.Options {
	o := &limumygo.Options{
		Look:     style.Look{Theme: style.Kohu()},
		Fonts:    d.Fonts,
		DrawIcon: drawIcon,
	}
	if sketch.On() {
		o.Draw = sketchDrawn
	}
	return o
}

// Built-in icons (same names as limu architecture icons, plus common extras).
var iconPaths = map[string]string{
	"database": `<path d="M4 6a8 3 0 1 0 16 0a8 3 0 1 0-16 0M4 6v12a8 3 0 0 0 16 0V6M4 12a8 3 0 0 0 16 0"/>`,
	"server":   `<path d="M3 4h18v7H3zM3 13h18v7H3zM7 7.5h.01M7 16.5h.01M11 7.5h6M11 16.5h6"/>`,
	"disk":     `<path d="M5 3h14v18H5zM12 6.5a4 4 0 1 0 0 8a4 4 0 1 0 0-8M12 10.5h.01M8 18h3"/>`,
	"internet": `<path d="M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0M3 12h18M12 3a13 13 0 0 0 0 18M12 3a13 13 0 0 1 0 18"/>`,
	"cloud":    `<path d="M7 18a4 4 0 0 1-.5-7.97A6 6 0 0 1 18 9.5a4.25 4.25 0 0 1-.5 8.5z"/>`,
	"user":     `<path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><path d="M12 11a4 4 0 1 0 0-8a4 4 0 1 0 0 8z"/>`,
	"users":    `<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><path d="M9 11a4 4 0 1 0 0-8a4 4 0 1 0 0 8z"/><path d="M22 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>`,
	"api":      `<path d="m18 16 4-4-4-4"/><path d="m6 8-4 4 4 4"/><path d="m14.5 4-5 16"/>`,
	"browser":  `<path d="M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M3 9h18"/>`,
	"mobile":   `<path d="M9 3h6a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H9a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M11 17h2"/>`,
	"mail":     `<path d="M4 4h16a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z"/><path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7"/>`,
	"lock":     `<path d="M5 11h14a2 2 0 0 1 2 2v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-7a2 2 0 0 1 2-2z"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>`,
	"settings": `<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 1-2.1-.06l-.15-.1a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.2a2 2 0 0 1-1 1.74l-.15.08a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.1a2 2 0 0 1 2.1-.06l.15.09a2 2 0 0 1 1 1.74V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 1 2.1.06l.15.1a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.2a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.1a2 2 0 0 1-2.1.06l-.15-.09a2 2 0 0 1-1-1.74V4a2 2 0 0 0-2-2z"/><path d="M12 15a3 3 0 1 0 0-6a3 3 0 0 0 0 6z"/>`,
	"folder":   `<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>`,
	"file":     `<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>`,
	"queue":    `<path d="M16 16h6"/><path d="M2 16h6"/><path d="M12 2v6"/><path d="M8 8h8v8H8z"/>`,
	"function": `<path d="M9 20H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h5"/><path d="M15 4h5a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-5"/><path d="M9 12h6"/>`,
	"search":   `<path d="M11 19a8 8 0 1 0 0-16a8 8 0 0 0 0 16z"/><path d="m21 21-4.3-4.3"/>`,
	"shield":   `<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/>`,
	"key":      `<path d="m15.5 7.5 2.3 2.3a1 1 0 0 0 1.4 0l2.1-2.1a1 1 0 0 0 0-1.4L19 4"/><path d="m21 2-9.6 9.6"/><path d="M7.5 21a5.5 5.5 0 1 0 0-11a5.5 5.5 0 0 0 0 11z"/>`,
	"bug":      `<path d="m8 2 1.88 1.88"/><path d="M14.12 3.88 16 2"/><path d="M9 7.13v-1a3.003 3.003 0 1 1 6 0v1"/><path d="M12 20c-3.3 0-6-2.7-6-6v-3a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v3c0 3.3-2.7 6-6 6"/><path d="M12 20v-9"/><path d="M6.53 9C4.6 8.8 3 7.1 3 5"/><path d="M6 13H2"/><path d="M6 17l-4 4"/><path d="M21 5c0 2.1-1.6 3.8-3.53 4"/><path d="M22 13h-4"/><path d="M18 17l4 4"/>`,
	"terminal": `<path d="m4 17 6-6-6-6"/><path d="M12 19h8"/>`,
	"package":  `<path d="m7.5 4.27 9 5.15"/><path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="M12 22V12"/>`,
}

func iconMarkup(name string) string { return iconPaths[name] }

var iconSVGs = func() map[string]*ui.SVG {
	m := make(map[string]*ui.SVG, len(iconPaths))
	for name, path := range iconPaths {
		m[name] = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">` + path + `</svg>`))
	}
	return m
}()

func drawIcon(p *ui.Painter, name string, r ui.Rect, c mygostyle.Color) {
	svg, ok := iconSVGs[name]
	if !ok {
		return
	}
	p.Icon(svg, r, c)
}
