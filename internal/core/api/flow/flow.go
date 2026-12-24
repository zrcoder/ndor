package flow

import (
	flowlib "github.com/zrcoder/ndor/internal/core/flow"
	"github.com/zrcoder/ndor/internal/core/prelude"
	"github.com/zrcoder/ndor/internal/core/xgoerr"
)

const XGoPackage = true

type Node = flowlib.Node
type Style = flowlib.Style

type App struct {
	xgoerr.App
	prelude.Base
	prelude.FlowBase
	Ctx *flowlib.Context
}

func XGot_App_Main(a xgoerr.Runner) { a.MainEntry() }

func (a *App) SetContext(c *flowlib.Context) { a.Ctx = c }

func (a *App) Node(label string) *Node { return a.Ctx.NewNode(label) }

func (a *App) Style() *Style { return flowlib.NewStyle() }

// Direction sets the overall layout direction: down (default), up, left or
// right.
func (a *App) Direction(name string) { a.Ctx.Direction(name) }

// Sequence switches the diagram to a sequence diagram.
func (a *App) Sequence() { a.Ctx.Sequence() }

// Autonumber enables message numbering in sequence diagrams.
func (a *App) Autonumber() { a.Ctx.Autonumber() }

// Alt starts an alt block.
func (a *App) Alt(label string) { a.Ctx.Alt(label) }

func (a *App) Else_(label string) { a.Ctx.Else(label) }

// Opt starts an opt block.
func (a *App) Opt(label string) { a.Ctx.Opt(label) }

// Loop starts a loop block.
func (a *App) Loop(label string) { a.Ctx.Loop(label) }

// Par starts a par block.
func (a *App) Par(label string) { a.Ctx.Par(label) }

// And starts an and section in a par block.
func (a *App) And(label string) { a.Ctx.And(label) }

func (a *App) Break_(label string) { a.Ctx.Break(label) }

// Critical starts a critical block.
func (a *App) Critical(label string) { a.Ctx.Critical(label) }

// Option starts an option section in a critical block.
func (a *App) Option(label string) { a.Ctx.Option(label) }

// Box starts a participant box.
func (a *App) Box(label string) { a.Ctx.Box(label) }

// End closes a sequence block.
func (a *App) End() { a.Ctx.End() }

// Activate activates a participant (sequence diagrams).
func (a *App) Activate(n *Node) { a.Ctx.Activate(n) }

// Deactivate deactivates a participant (sequence diagrams).
func (a *App) Deactivate(n *Node) { a.Ctx.Deactivate(n) }

// Create creates a participant at runtime (sequence diagrams).
func (a *App) Create(n *Node) { a.Ctx.Create(n) }

// Destroy destroys a participant (sequence diagrams).
func (a *App) Destroy(n *Node) { a.Ctx.Destroy(n) }

// Note adds a note. pos is "left", "right", or "over"; args are nodes and/or text.
func (a *App) Note(pos string, args ...any) { a.Ctx.Note(pos, args...) }

// Link adds an edge from a to b. label may be omitted.
func (a *App) Link(x, y *Node, label ...string) *flowlib.Edge {
	s := ""
	if len(label) > 0 {
		s = label[0]
	}
	return a.Ctx.Link(x, y, s)
}

func (*App) Rectangle() string         { return "rectangle" }
func (*App) Circle() string            { return "circle" }
func (*App) Diamond() string           { return "diamond" }
func (*App) Oval() string              { return "oval" }
func (*App) Stadium() string           { return "stadium" }
func (*App) Hexagon() string           { return "hexagon" }
func (*App) Cylinder() string          { return "cylinder" }
func (*App) Db() string                { return "db" }
func (*App) Subroutine() string        { return "subroutine" }
func (*App) Parallelogram() string     { return "parallelogram" }
func (*App) Inv_parallelogram() string { return "inv_parallelogram" }
func (*App) Parallelogram_alt() string { return "parallelogram_alt" }
func (*App) Trapezoid() string         { return "trapezoid" }
func (*App) Inv_trapezoid() string     { return "inv_trapezoid" }
func (*App) Trapezoid_alt() string     { return "trapezoid_alt" }
func (*App) Asymmetric() string        { return "asymmetric" }
func (*App) Flag() string              { return "flag" }
func (*App) Actor() string             { return "actor" }
func (*App) Left() string              { return "left" }
func (*App) Right() string             { return "right" }
func (*App) Boundary() string          { return "boundary" }
func (*App) Control() string           { return "control" }
func (*App) Entity() string            { return "entity" }
func (*App) Collections() string       { return "collections" }
func (*App) Cross() string             { return "cross" }
func (*App) Arrow() string             { return "arrow" }
func (*App) None() string              { return "none" }
func (*App) Over() string              { return "over" }
