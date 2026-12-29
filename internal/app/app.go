package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/comp"
	"github.com/zrcoder/ndor/internal/app/flow"
	"github.com/zrcoder/ndor/internal/app/ndor"
	"github.com/zrcoder/ndor/internal/app/turtle"
	"github.com/zrcoder/ndor/internal/font"
)

type App struct {
	ndor     *ndor.App
	turtle   *turtle.App
	flow     *flow.App
	selected *ui.Signal[int]
}

func New() *App {
	comp.LoadPrefs()
	return &App{
		ndor:     ndor.New(),
		turtle:   turtle.New(),
		flow:     flow.New(),
		selected: ui.NewSignal(0),
	}
}

func (a *App) View() {
	comp.WatchSettings()
	// The window is made anew when the sketch style changes: the font of its text is inherited
	// from the root, and its dialogs, which are made with it, follow the same setting.
	ui.DynamicOn(comp.SketchOn.Get, func(sketchOn bool) {
		comp.SettingsDialog()
		body := func() {
			comp.AnimatedTabs(a.selected, "Ndor", "Turtle", "Flow")
			ui.TabPanels(a.selected, a.ndor.View, a.turtle.View, a.flow.View)
		}
		root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
		if sketchOn {
			// Text styles are inherited, so the sketch font set here reaches the whole window.
			root.Style(s.Font(font.Sketch()))
		}
		root.Children(body)
	})
}
