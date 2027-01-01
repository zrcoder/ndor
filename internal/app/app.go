package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/comp"
	"github.com/zrcoder/ndor/internal/app/flow"
	"github.com/zrcoder/ndor/internal/app/ndor"
	"github.com/zrcoder/ndor/internal/app/turtle"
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
	ui.Effect(func() {
		c := ui.Current()
		if !comp.SketchOn.Get() {
			c.SetThemes(nil, nil)
			return
		}
		p := c.Preferences()
		c.SetThemes(comp.SketchTheme(ui.LightTheme().WithPreferences(p)), comp.SketchTheme(ui.DarkTheme().WithPreferences(p)))
	})
	// Remake the window when the sketch style changes, so the editor picks it up.
	ui.DynamicOn(comp.SketchOn.Get, func(bool) {
		comp.SettingsDialog()
		body := func() {
			// The empty space right of the tabs moves the frameless window.
			ui.Row().Style(s.Width(s.Fill)).DragWindow().Children(func() {
				comp.AnimatedTabs(a.selected, "Ndor", "Turtle", "Flow")
			})
			ui.TabPanels(a.selected, a.ndor.View, a.turtle.View, a.flow.View)
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(body)
	})
}
