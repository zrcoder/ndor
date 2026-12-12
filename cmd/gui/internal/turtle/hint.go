package turtle

import (
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

// hintView shows the current level's hint with a key button that fills in the
// reference solution.
func (a *App) hintView() {
	a.hint.WatchClose()
	ui.Show(a.hint.IsOpen, func() {
		if a.cfg == nil {
			return
		}
		m := locales.In(ui.Current().Locale())
		a.hint.View(comp.ToneInfo, m.Hint(), a.cfg.Hint.String(ui.Current().Locale()), func(close func()) {
			alertIcon(m.Solution(), "key-round").OnClick(func() {
				a.loadSolution()
				close()
			})
		})
	})
}
