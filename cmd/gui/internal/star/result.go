package star

import (
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

// result is the level-end feedback shown until it is dismissed.
type result struct {
	comp.Alert
	tone        feedback.Tone
	title, body string
	stars       int
}

func (r *result) show(tone feedback.Tone, title, body string, stars int) {
	r.tone, r.title, r.body, r.stars = tone, title, body, stars
	r.Open()
}

func (a *App) resultView(c *ui.Context) {
	if !a.result.IsOpen() {
		return
	}
	a.result.View(c, a.result.tone, a.result.title, a.result.body, func(close func()) {
		r, t, m := &a.result, c.Theme(), locales.In(c.Locale())
		if r.stars > 0 {
			ui.Row(c).Gap(t.Space(0.5)).Children(func() {
				for i := range 3 {
					star, color := icon.Must("star"), t.TextMuted
					if i < r.stars {
						star, color = icon.Filled("star"), t.Warning
					}
					ui.Icon(c, star).Size(16, 16).TextColor(color)
				}
			})
		}
		if r.tone == feedback.ToneSuccess && a.levelSel+1 < len(a.index.Levels) {
			next := alertIcon(c, m.Next(), "arrow-right")
			if kit.Clicked(next, sound.Tap) {
				a.selectLevel(c, a.levelSel+1)
				close()
			}
		}
	})
}

func alertIcon(c *ui.Context, label, glyph string) ui.Element {
	t := c.Theme()
	b := ui.ButtonBase(c).Label(label).Tooltip(label).Size(t.Space(7), t.Space(7)).Center().Radius(t.Radius)
	if b.Hovered() {
		b.Background(t.SurfaceHover)
	}
	b.Children(func() { ui.Icon(c, icon.Must(glyph)).Size(16, 16).TextColor(t.Text) })
	return b
}
