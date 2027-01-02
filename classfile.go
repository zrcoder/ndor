// Package ndor provides XGo class frameworks that compile classfiles into SVG.
package ndor

import (
	"fmt"
	"os"
	"path/filepath"

	apiflow "github.com/zrcoder/ndor/internal/core/api/flow"
	apindor "github.com/zrcoder/ndor/internal/core/api/ndor"
	apiturtle "github.com/zrcoder/ndor/internal/core/api/turtle"
	"github.com/zrcoder/ndor/internal/core/classfile"
	coreflow "github.com/zrcoder/ndor/internal/core/flow"
	"github.com/zrcoder/ndor/internal/core/flow/model"
	corendor "github.com/zrcoder/ndor/internal/core/ndor"
	coreseturtle "github.com/zrcoder/ndor/internal/core/turtle"
)

const XGoPackage = true

// App is the project base class of the ndor XGo class framework.
// Its methods set project options in a *_app.gox classfile.
type App struct {
	sketch bool
	outDir string
}

// NdorApp is the base class for *_ndor.gox work classfiles.
type NdorApp struct {
	apindor.App
}

// FlowApp is the base class for *_flow.gox work classfiles.
type FlowApp struct {
	apiflow.App
}

// TurtleApp is the base class for *_turtle.gox work classfiles.
type TurtleApp struct {
	apiturtle.App
}

// Drawing is the contract of a *_ndor.gox work class.
type Drawing interface {
	Main()
	Classfname() string
}

// Diagram is the contract of a *_flow.gox work class.
type Diagram interface {
	Main()
	Classfname() string
}

// Turtle is the contract of a *_turtle.gox work class.
type Turtle interface {
	Main()
	Classfname() string
}

// Flow diagram types are re-exported from the public module root so that
// classfiles can name them (e.g. `var prev *Node`). The aliases keep the
// canonical model types while avoiding an import of the internal api package.
type (
	Node  = apiflow.Node
	Style = apiflow.Style
	Edge  = apiflow.Edge
)

// XGot_App_Main compiles every work classfile of the project into its SVG.
func XGot_App_Main(app any, ndorWorks []Drawing, flowWorks []Diagram, turtleWorks []Turtle) {
	if entry, ok := app.(interface{ MainEntry() }); ok {
		entry.MainEntry()
	}
	sketch, outDir := false, "."
	if cfg, ok := app.(interface{ svgConfig() (bool, string) }); ok {
		sketch, outDir = cfg.svgConfig()
	}
	for _, w := range ndorWorks {
		svg, err := ndorSVG(w, sketch)
		fail(err)
		fail(writeSVG(outDir, w.Classfname(), svg))
	}
	for _, w := range flowWorks {
		svg, err := flowSVG(w, sketch)
		fail(err)
		fail(writeSVG(outDir, w.Classfname(), svg))
	}
	for _, w := range turtleWorks {
		svg, err := turtleSVG(w, sketch)
		fail(err)
		fail(writeSVG(outDir, w.Classfname(), svg))
	}
}

// Main binds the drawing context before user statements run.
func (a *NdorApp) Main() { classfile.Bind(a, corendor.NewContext()) }

// Main binds the diagram context before user statements run.
func (a *FlowApp) Main() { classfile.Bind(a, &model.Context{}) }

// Main binds the turtle command list before user statements run.
func (a *TurtleApp) Main() { classfile.Bind(a, &[]apiturtle.Cmd{}) }

// Sketch sets the hand-drawn style for all generated SVG files.
func (a *App) Sketch(v bool) { a.sketch = v }

// OutDir sets the directory for generated SVG files. The default is the current directory.
func (a *App) OutDir(dir string) { a.outDir = dir }

// XGot_NdorApp_Svg is the template recv method Svg for *_ndor.gox work classes.
func XGot_NdorApp_Svg[T Drawing](g T, sketchFlag ...bool) ([]byte, error) {
	return ndorSVG(g, sketchFlag...)
}

// XGot_FlowApp_Svg is the template recv method Svg for *_flow.gox work classes.
func XGot_FlowApp_Svg[T Diagram](g T, sketchFlag ...bool) ([]byte, error) {
	return flowSVG(g, sketchFlag...)
}

// XGot_TurtleApp_Svg is the template recv method Svg for *_turtle.gox work classes.
func XGot_TurtleApp_Svg[T Turtle](g T, sketchFlag ...bool) ([]byte, error) {
	return turtleSVG(g, sketchFlag...)
}

func fail(err error) {
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func writeSVG(dir, name string, svg []byte) error {
	path := filepath.Join(dir, name+".svg")
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, svg, 0644)
}

func ndorSVG(g Drawing, sketchFlag ...bool) ([]byte, error) {
	g.Main()
	if err := classfile.TakeErr(g); err != nil {
		return nil, err
	}
	sketchMode := len(sketchFlag) > 0 && sketchFlag[0]
	return classfile.Bound[*corendor.Context](g).Drawing.SVG(sketchMode), nil
}

func flowSVG(g Diagram, sketchFlag ...bool) ([]byte, error) {
	g.Main()
	if err := classfile.TakeErr(g); err != nil {
		return nil, err
	}
	d, err := coreflow.Build(classfile.Bound[*model.Context](g))
	if err != nil {
		return nil, err
	}
	sketchMode := len(sketchFlag) > 0 && sketchFlag[0]
	return d.SVG(sketchMode), nil
}

func turtleSVG(g Turtle, sketchFlag ...bool) ([]byte, error) {
	g.Main()
	if err := classfile.TakeErr(g); err != nil {
		return nil, err
	}
	cmds := classfile.Bound[*[]apiturtle.Cmd](g)
	p := coreseturtle.Build(*cmds)
	for !p.Done() {
		p.Advance()
	}
	sketchMode := len(sketchFlag) > 0 && sketchFlag[0]
	return p.SVG(sketchMode), nil
}

func (a *App) svgConfig() (sketch bool, outDir string) {
	outDir = a.outDir
	if outDir == "" {
		outDir = "."
	}
	return a.sketch, outDir
}
