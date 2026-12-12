package turtle

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/icon"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

// result is the level-end feedback shown until it is dismissed.
type result struct {
	comp.Alert
	tone  comp.Tone
	title string
	stars int
}

func (r *result) show(tone comp.Tone, title string, stars int) {
	r.tone, r.title, r.stars = tone, title, stars
	r.Open()
}

func (a *App) resultView() {
	a.result.WatchClose()
	ui.Show(a.result.IsOpen, func() {
		c := ui.Current()
		a.result.View(a.result.tone, a.result.title, "", func(close func()) {
			r := &a.result
			m := locales.In(c.Locale())
			// UI Row with gap
			ui.Row().Style(s.Gap(2)).Children(func() {
				for i := range 3 {
					star, color := icon.Must("star"), s.Palette.TextMuted
					if i < r.stars {
						star, color = icon.Filled("star"), s.Palette.Warning
					}
					ui.Icon(star).Style(s.Width(16), s.Height(16), s.TextColor(color))
				}
			})
			if r.tone == comp.ToneSuccess && a.levelSel+1 < len(a.index.Levels) {
				alertIcon(m.Next(), "arrow-right").OnClick(func() {
					a.selectLevel(a.levelSel + 1)
					close()
				})
			}
		})
	})
}

func alertIcon(label, glyph string) ui.Element {
	b := ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center), s.Radius(6))
	b = b.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
	b.Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text)) })
	return b
}
