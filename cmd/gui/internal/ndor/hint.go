package ndor

import (
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

// hintView shows the current level's hint with a key button that fills in the
// reference solution.
func (a *App) hintView(c *ui.Context) {
	if !a.hint.IsOpen() || a.level == nil {
		return
	}
	m, lv := locales.In(c.Locale()), a.level
	a.hint.View(c, feedback.ToneInfo, m.Hint(), lv.Hint.String(c.Locale()), func(close func()) {
		comp.IconButton(c, comp.IconButtonOption{Icon: icon.Must("key-round"), OnClick: func() {
			a.useSolution(c)
			close()
		}})
	})
}

// useSolution fills the editor with the level's reference solution.
func (a *App) useSolution(c *ui.Context) {
	if a.level == nil {
		return
	}
	a.ws.Editor.Buffer.Set(a.level.Solution)
	if c != nil {
		c.Invalidate()
	}
}
