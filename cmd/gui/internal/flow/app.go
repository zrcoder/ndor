// Package flow describes the flow workspace UI.
package flow

import (
	"io/fs"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/icon"
	flowlib "github.com/zrcoder/ndor/flow"
)

const freeCode = `a := node("A").shape("diamond")
b := node("B").style({
    fill: "red"
})
connect(a, b, "hi").animated(true)
`

// App is the flow workspace: code on the right, the diagram on the left.
type App struct {
	ws      *comp.Workspace
	diagram *flowlib.Diagram
	notice  comp.Notice
}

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

// New creates a flow app.
func New(fsys fs.FS) *App {
	a := &App{}
	a.ws = comp.NewWorkspace(fsys, comp.WorkspaceConfig{
		Code:      freeCode,
		DocModule: "flow",
		Canvas:    a.canvas,
		OnRun:     a.runCode,
	})
	return a
}

func (a *App) View() {
	a.ws.View()
	a.notice.View()
}

func (a *App) canvas() {
	ui.Themed(ui.LightTheme()).Style(s.Width(s.Percent(50)), s.Height(s.Fill)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255))).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if a.diagram != nil {
				a.diagram.Draw(p, r)
			}
		})
		ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(48)).Children(func() {
			ui.Spacer()
			if a.diagram != nil {
				comp.IconButton(comp.IconButtonOption{Icon: icon.Must("download"), OnClick: a.saveImage})
			}
		})
	})
}

func (a *App) saveImage() {
	comp.SaveSVG("flow.svg", a.diagram.SVG(), &a.notice)
}

func (a *App) runCode() {
	a.compile()
	a.ws.Bump()
}
