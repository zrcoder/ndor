package main

import (
	"embed"

	"github.com/ELY-Open-Source/CrychicUI/navigation"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/flow"
	"github.com/zrcoder/ndor/cmd/gui/internal/ndor"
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

func (a *App) view(c *ui.Context) {
	names := []string{"Ndor", "Turtle", "Flow"}
	navigation.UnderlineTabs(c, "tabs", names, &a.selectedTab)
	switch a.selectedTab {
	case 0:
		a.ndor.View(c)
	case 1:
		a.turtle.View(c)
	case 2:
		a.flow.View(c)
	}
}
