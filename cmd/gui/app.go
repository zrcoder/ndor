package main

import (
	"embed"

	"github.com/ELY-Open-Source/CrychicUI/navigation"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/cmd/gui/internal/jsonviewer"
	"github.com/zrcoder/ndor/cmd/gui/internal/ndor"
	"github.com/zrcoder/ndor/cmd/gui/internal/star"
	"github.com/zrcoder/ndor/cmd/gui/internal/turtle"
)

//go:embed resources
var resourcesFS embed.FS

type App struct {
	ndor        *ndor.App
	turtle      *turtle.App
	star        *star.App
	json        *jsonviewer.App
	selectedTab int
}

func NewApp() *App {
	return &App{
		ndor:   ndor.New(resourcesFS),
		turtle: turtle.New(resourcesFS),
		star:   star.New(resourcesFS),
		json:   jsonviewer.New(),
	}
}

func (a *App) view(c *ui.Context) {
	names := []string{"Ndor", "Turtle", "Star", "JSON"}
	navigation.UnderlineTabs(c, "tabs", names, &a.selectedTab)
	switch a.selectedTab {
	case 0:
		a.ndor.View(c)
	case 1:
		a.turtle.View(c)
	case 2:
		a.star.View(c)
	default:
		a.json.View(c)
	}
}
