package app

import (
	"io/fs"

	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/internal/app/comp"
	"github.com/zrcoder/ndor/internal/app/flow"
	"github.com/zrcoder/ndor/internal/app/ndor"
	"github.com/zrcoder/ndor/internal/app/sound"
	"github.com/zrcoder/ndor/internal/app/turtle"
)

type App struct {
	ndor   *ndor.App
	turtle *turtle.App
	flow   *flow.App
}

func New(fsys fs.FS) *App {
	comp.LoadPrefs()
	return &App{
		ndor:   ndor.New(fsys),
		turtle: turtle.New(fsys),
		flow:   flow.New(fsys),
	}
}

func (a *App) View() {
	comp.WatchSettings()
	selected := ui.NewSignal(0)
	first := true
	ui.Watch(selected.Get, func(_, _ int) {
		if first { // Watch fires on init; skip so startup doesn't play a sound
			first = false
			return
		}
		sound.Play(sound.Select)
	})
	comp.SettingsDialog()
	comp.AnimatedTabs(selected, "Ndor", "Turtle", "Flow")
	ui.TabPanels(selected, a.ndor.View, a.turtle.View, a.flow.View)
}
