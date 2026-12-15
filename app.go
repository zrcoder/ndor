package main

import (
	"embed"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/internal/app/comp"
	"github.com/zrcoder/ndor/internal/app/flow"
	"github.com/zrcoder/ndor/internal/app/ndor"
	"github.com/zrcoder/ndor/internal/app/sound"
	"github.com/zrcoder/ndor/internal/app/turtle"
)

//go:embed assets
var assetsFS embed.FS

type app struct {
	ndor   *ndor.App
	turtle *turtle.App
	flow   *flow.App
}

func newApp() *app {
	comp.LoadPrefs()
	return &app{
		ndor:   ndor.New(assetsFS),
		turtle: turtle.New(assetsFS),
		flow:   flow.New(assetsFS),
	}
}

func (a *app) view() {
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
