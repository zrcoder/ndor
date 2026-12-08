// Package flow describes the flow workspace UI.
package flow

import (
	"io/fs"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	flowlib "github.com/zrcoder/ndor/flow"
)

const freeCode = `a := node("A")
a.shape = "diamond"
b := node("B")
b.style = {
    fill: "red"
}
con := connect(a, b, "hi")
con.animated = true
`

// App is the flow workspace: code on the right, the diagram on the left.
type App struct {
	ws      *comp.Workspace
	diagram *flowlib.Diagram
	notice  comp.Notice
}

// New creates a flow app.
func New(fsys fs.FS) *App {
	a := &App{}
	a.ws = comp.NewWorkspace(fsys, comp.WorkspaceConfig{
		Code:      freeCode,
		DocModule: "flow",
		Canvas:    a.canvas,
		OnRun:     a.runCode,
	})
	a.compile()
	return a
}

func (a *App) View(c *ui.Context) {
	a.ws.View(c)
	a.notice.View(c)
}

func (a *App) canvas(c *ui.Context) {
	ui.Themed(c, ui.LightTheme()).WidthPercent(50).Fill().Children(func() {
		ui.Box(c).Fill().Background(ui.RGB(255, 255, 255)).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if a.diagram != nil {
				a.diagram.Draw(p, r)
			}
		})
		ui.Row(c).Absolute().Top(0).Left(0).Right(0).Height(48).Children(func() {
			ui.Spacer(c)
			if a.diagram != nil {
				comp.IconButton(c, comp.IconButtonOption{Icon: icon.Must("download"), OnClick: a.saveImage})
			}
		})
	})
}

func (a *App) saveImage() {
	comp.SaveSVG("flow.svg", a.diagram.SVG(), &a.notice)
}

func (a *App) runCode(c *ui.Context) {
	a.compile()
	c.Invalidate()
}

// compile renders the editor's code into the preview and surfaces its error.
func (a *App) compile() {
	diagram, lineErr := flowlib.Compile(a.ws.Editor.Buffer.String())
	if lineErr != nil {
		a.diagram = nil
		a.ws.MakeError(lineErr.Number, lineErr.Msg)
		return
	}
	a.ws.ClearError()
	a.diagram = diagram
}
