package main

import (
	"log"
	"os"

	"github.com/zrcoder/ndor/flow"
)

func main() {
	xgoCode := `
a := node("Push")
b := node("Tests pass?").shape(diamond)
c := node("Deploy")
d := node("Fix")

link a, b
link b, c, "Yes"
link b, d, "No"
`
	diagram, err := flow.Compile(xgoCode)
	if err != nil {
		log.Fatal(err)
	}
	data := diagram.SVG()
	if err := os.WriteFile("hello.svg", data, 0644); err != nil {
		log.Fatal(err)
	}
}
