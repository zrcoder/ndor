package main

import (
	"embed"

	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/flow"
	"github.com/zrcoder/ndor/cmd/gui/internal/ndor"
	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
	"github.com/zrcoder/ndor/cmd/gui/internal/turtle"
)

//go:embed assets
var assetsFS embed.FS

type App struct {
	ndor        *ndor.App
	turtle      *turtle.App
	flow        *flow.App
	selectedTab int
}

func NewApp() *App {
	comp.LoadPrefs()
	return &App{
		ndor:   ndor.New(assetsFS),
		turtle: turtle.New(assetsFS),
		flow:   flow.New(assetsFS),
	}
}

func (a *App) view() {
	comp.WatchSettings()
	selected := ui.NewSignal(0)
	first := true
	ui.Watch(selected.Get, func(_, _ int) {
		if first {
			first = false
			return
		}
		sound.Play(sound.Select)
	})
	comp.SettingsDialog()
	comp.AnimatedTabs(selected, "Ndor", "Turtle", "Flow")
	ui.TabPanels(selected, a.ndor.View, a.turtle.View, a.flow.View)
}
