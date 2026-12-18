package app

import (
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

func New() *App {
	comp.LoadPrefs()
	return &App{
		ndor:   ndor.New(),
		turtle: turtle.New(),
		flow:   flow.New(),
	}
}

func (a *App) View() {
	comp.WatchSettings()
	selected := ui.NewSignal(0)
	comp.WatchChange(selected.Get, func(_, _ int) { sound.Play(sound.Select) })
	comp.SettingsDialog()
	comp.AnimatedTabs(selected, "Ndor", "Turtle", "Flow")
	ui.TabPanels(selected, a.ndor.View, a.turtle.View, a.flow.View)
}
