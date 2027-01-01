package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/internal/app"
)

func main() {
	log.SetFlags(log.Lshortfile)

	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
	}))

	ndorApp := app.New()

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Ndor",
			Width:     1600,
			Height:    1000,
			MinWidth:  900,
			MinHeight: 600,
			Content:   ui.View(ndorApp.View),
			Frameless: true,
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
