package flow

import (
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/comp"
	"github.com/zrcoder/ndor/internal/app/locales"
)

// hintView shows the current level's hint with a key button that fills in the
// reference solution.
func (a *App) hintView() {
	a.hint.WatchClose()
	ui.Show(a.hint.IsOpen, func() {
		if a.level == nil {
			return
		}
		m, lv := locales.In(ui.Current().Locale()), a.level
		a.hint.View(comp.ToneInfo, m.Hint(), lv.Hint.String(ui.Current().Locale()), func(close func()) {
			comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("key-round"), Label: m.Solution(), OnClick: func() {
				a.useSolution()
				close()
			}})
		})
	})
}

// useSolution fills the editor with the level's reference solution.
func (a *App) useSolution() {
	if a.level == nil {
		return
	}
	a.ws.Editor.Buffer.Set(a.level.Solution)
	a.ws.Bump()
}
