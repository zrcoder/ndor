// Package ndor provides XGo class frameworks that compile classfiles into SVG.
package ndor

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	apiflow "github.com/zrcoder/ndor/internal/core/api/flow"
	apindor "github.com/zrcoder/ndor/internal/core/api/ndor"
	apiturtle "github.com/zrcoder/ndor/internal/core/api/turtle"
	"github.com/zrcoder/ndor/internal/core/classfile"
	coreflow "github.com/zrcoder/ndor/internal/core/flow"
	"github.com/zrcoder/ndor/internal/core/flow/model"
	corendor "github.com/zrcoder/ndor/internal/core/ndor"
	coreseturtle "github.com/zrcoder/ndor/internal/core/turtle"
	"github.com/zrcoder/ndor/internal/sketch"
)

const XGoPackage = true

// App is the project base class of the ndor XGo class framework.
type App struct{}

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

// XGot_App_Main compiles every work classfile of the project into its SVG.
func XGot_App_Main(_ any, ndorWorks []Drawing, flowWorks []Diagram, turtleWorks []Turtle) {
	for _, w := range ndorWorks {
		svg, err := ndorSVG(w)
		fail(err)
		fail(writeSVG(w.Classfname()+".svg", svg))
	}
	for _, w := range flowWorks {
		svg, err := flowSVG(w)
		fail(err)
		fail(writeSVG(w.Classfname()+".svg", svg))
	}
	for _, w := range turtleWorks {
		svg, err := turtleSVG(w)
		fail(err)
		fail(writeSVG(w.Classfname()+".svg", svg))
	}
}

// Main binds the drawing context before user statements run.
func (a *NdorApp) Main() { classfile.Bind(a, corendor.NewContext()) }

// Main binds the diagram context before user statements run.
func (a *FlowApp) Main() { classfile.Bind(a, &model.Context{}) }

// Main binds the turtle command list before user statements run.
func (a *TurtleApp) Main() { classfile.Bind(a, &[]apiturtle.Cmd{}) }

// XGot_NdorApp_Svg is the template recv method Svg for *_ndor.gox work classes.
func XGot_NdorApp_Svg[T Drawing](g T) ([]byte, error) {
	return ndorSVG(g)
}

// XGot_FlowApp_Svg is the template recv method Svg for *_flow.gox work classes.
func XGot_FlowApp_Svg[T Diagram](g T) ([]byte, error) {
	return flowSVG(g)
}

// XGot_TurtleApp_Svg is the template recv method Svg for *_turtle.gox work classes.
func XGot_TurtleApp_Svg[T Turtle](g T) ([]byte, error) {
	return turtleSVG(g)
}

// XGot_NdorApp_Sketch marks a work class so its Svg renders in sketch mode.
func XGot_NdorApp_Sketch[T Drawing](g T) T {
	sketchMarks.Store(g, true)
	return g
}

// XGot_FlowApp_Sketch marks a work class so its Svg renders in sketch mode.
func XGot_FlowApp_Sketch[T Diagram](g T) T {
	sketchMarks.Store(g, true)
	return g
}

// XGot_TurtleApp_Sketch marks a work class so its Svg renders in sketch mode.
func XGot_TurtleApp_Sketch[T Turtle](g T) T {
	sketchMarks.Store(g, true)
	return g
}

var sketchMarks sync.Map

func fail(err error) {
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func writeSVG(path string, svg []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, svg, 0644)
}

func ndorSVG(g Drawing) ([]byte, error) {
	g.Main()
	if err := classfile.TakeErr(g); err != nil {
		return nil, err
	}
	was := sketch.On()
	if _, ok := sketchMarks.LoadAndDelete(g); ok {
		sketch.Set(true)
	}
	defer sketch.Set(was)
	return classfile.Bound[*corendor.Context](g).Drawing.SVG(), nil
}

func flowSVG(g Diagram) ([]byte, error) {
	g.Main()
	if err := classfile.TakeErr(g); err != nil {
		return nil, err
	}
	was := sketch.On()
	if _, ok := sketchMarks.LoadAndDelete(g); ok {
		sketch.Set(true)
	}
	defer sketch.Set(was)
	d, err := coreflow.Build(classfile.Bound[*model.Context](g))
	if err != nil {
		return nil, err
	}
	return d.SVG(), nil
}

func turtleSVG(g Turtle) ([]byte, error) {
	g.Main()
	if err := classfile.TakeErr(g); err != nil {
		return nil, err
	}
	was := sketch.On()
	if _, ok := sketchMarks.LoadAndDelete(g); ok {
		sketch.Set(true)
	}
	defer sketch.Set(was)
	cmds := classfile.Bound[*[]apiturtle.Cmd](g)
	p := coreseturtle.Build(*cmds)
	for !p.Done() {
		p.Advance()
	}
	return p.SVG(), nil
}
