package turtle

import (
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/kit"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

func (a *App) hintView(c *ui.Context) {
	if !a.hint.IsOpen() || a.cfg == nil {
		return
	}
	m := locales.In(c.Locale())
	a.hint.View(c, feedback.ToneInfo, m.Hint(), a.cfg.Hint.String(c.Locale()), func(close func()) {
		solution := alertIcon(c, m.Solution(), "key-round")
		if kit.Clicked(solution, sound.Tap) {
			a.loadSolution(c)
			close()
		}
	})
}
