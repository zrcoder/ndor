package turtle

import (
	"github.com/zrcoder/ndor/internal/core/parse"
	"github.com/zrcoder/ndor/internal/core/prelude"
	"github.com/zrcoder/ndor/internal/core/xgoerr"
)

const XGoPackage = true

type Cmd struct {
	Kind  string // "step" | "turn" | "penUp" | "penDown" | "setColor" | "setWidth" | "clear" | "home"
	Val   float64
	Color [4]uint8
}

type App struct {
	xgoerr.App
	prelude.Base
	cmds *[]Cmd
}

func XGot_App_Main(a xgoerr.Runner) { a.MainEntry() }

func (a *App) SetCmds(p *[]Cmd) { a.cmds = p }

func (a *App) push(kind string, val float64) {
	*a.cmds = append(*a.cmds, Cmd{Kind: kind, Val: val})
}

// Step moves the turtle d steps (user units, 1 = 1 grid cell);
// a negative d moves it backward. d may be an int or a float.
func (a *App) Step(d any) {
	v, ok := parse.Float(d)
	if !ok {
		a.SetErr(&xgoerr.LineError{Flag: "step", Msg: "step expects a number"})
		return
	}
	a.push("step", v)
}

// Left turns the turtle left by d degrees.
func (a *App) Left(d float64) { a.push("turn", d) }

// Right turns the turtle right by d degrees.
func (a *App) Right(d float64) { a.push("turn", -d) }

// Color sets the pen color. Accepts a color name string (e.g. "red", "#ff0000")
// or 3-4 numeric args (r, g, b[, a]); alpha defaults to 255.
func (a *App) Color(args ...any) {
	c, ok := parse.Color(args...)
	if !ok {
		a.SetErr(&xgoerr.LineError{Flag: "color", Msg: "invalid color"})
		return
	}
	*a.cmds = append(*a.cmds, Cmd{Kind: "setColor", Color: [4]uint8{c.R, c.G, c.B, c.A}})
}

// Width sets the pen width.
func (a *App) Width(w float64) { a.push("setWidth", w) }

// Clear clears the drawing and resets the turtle.
func (a *App) Clear() {
	*a.cmds = []Cmd{{Kind: "clear"}}
}

// Home resets the turtle position and angle without clearing the drawing.
func (a *App) Home() { a.push("home", 0) }

// Pen lifts or lowers the pen. Accepts "up" or "down" (default).
func (a *App) Pen(args ...string) {
	if len(args) > 0 && args[0] == "up" {
		a.push("penUp", 0)
		return
	}
	a.push("penDown", 0)
}
