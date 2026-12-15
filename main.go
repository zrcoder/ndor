package main

import (
	"embed"
	"log"

	"github.com/zrcoder/ndor/internal/app"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

//go:embed assets
var assetsFS embed.FS

func main() {
	log.SetFlags(log.Lshortfile)

	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
	}))

	ndorApp := app.New(assetsFS)

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Ndor",
			Width:     1400,
			Height:    800,
			Content:   ui.View(ndorApp.View),
			Frameless: true,
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
