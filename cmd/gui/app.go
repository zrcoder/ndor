package main

import (
	"embed"

	"github.com/ELY-Open-Source/CrychicUI/navigation"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/ndor"
	"github.com/zrcoder/ndor/cmd/gui/internal/turtle"
)

//go:embed resources
var resourcesFS embed.FS

type App struct {
	ndor        *ndor.App
	turtle      *turtle.App
	selectedTab int
}

func NewApp() *App {
	comp.LoadPrefs()
	return &App{
		ndor:   ndor.New(resourcesFS),
		turtle: turtle.New(resourcesFS),
	}
}

func (a *App) view(c *ui.Context) {
	names := []string{"Ndor", "Turtle"}
	navigation.UnderlineTabs(c, "tabs", names, &a.selectedTab)
	switch a.selectedTab {
	case 0:
		a.ndor.View(c)
	default:
		a.turtle.View(c)
	}
}
