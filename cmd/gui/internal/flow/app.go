// Package flow describes the flow workspace UI.
package flow

import (
	"io/fs"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/icon"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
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

	levels   LevelsIndex
	levelSel int // -1 is free drawing
	level    *Level
	freeBuf  string // editor text kept while tutorial mode is on
	hint     comp.Alert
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
	levels, err := LoadLevels(fsys)
	if err != nil {
		panic(err)
	}
	a := &App{levels: levels, levelSel: -1}
	a.ws = comp.NewWorkspace(fsys, comp.WorkspaceConfig{
		Code:      freeCode,
		DocModule: "flow",
		Canvas:    a.canvas,
		OnRun:     a.runCode,
		OnPractice: func(level int) {
			a.selectLevel(level)
		},
		OnHelp: func() {
			if a.level != nil {
				a.hint.Open()
			} else {
				a.ws.Docs()
			}
		},
	})
	return a
}

func (a *App) View() {
	a.ws.View()
	a.hintView()
	a.notice.View()
}

func (a *App) canvas() {
	m := locales.In(ui.Current().Locale())
	ui.Themed(ui.LightTheme()).Style(s.Width(s.Percent(50)), s.Height(s.Fill)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255))).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if a.diagram != nil {
				a.diagram.Draw(p, r)
			}
		})
		ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(48)).Children(func() {
			if a.level != nil {
				ui.MenuButton(a.level.Name.String(ui.Current().Locale()), func(menu *ui.Menu) {
					a.buildLevelMenu(menu)
				}).Style(s.Margin(0, 2, 0, 10))
				comp.HelpPopover(m.Hint(), a.level.Hint.String(ui.Current().Locale()))
			}
			ui.Spacer()
			if a.level == nil {
				if a.diagram != nil {
					comp.IconButton(comp.IconButtonOption{Icon: icon.Must("download"), OnClick: a.saveImage})
				}
				return
			}
			comp.IconButton(comp.IconButtonOption{Icon: icon.Must("rotate-ccw"), OnClick: a.reset})
			if a.levelSel+1 < len(a.levels.Items) {
				comp.IconButton(comp.IconButtonOption{Icon: icon.Must("arrow-right"), OnClick: func() { a.selectLevel(a.levelSel + 1) }})
			}
		})
	})
}

// buildLevelMenu offers chapters as submenus, marking the current choice.
func (a *App) buildLevelMenu(menu *ui.Menu) {
	m := locales.In(ui.Current().Locale())
	for ch, items := range a.levels.levelGroups() {
		if len(items) == 0 {
			continue
		}
		menu.Submenu(m.Chapter(ch+1), func(sub *ui.Menu) {
			for _, i := range items {
				item := sub.Item(a.levels.Items[i].Name.String(ui.Current().Locale()))
				item.Radio(i == a.levelSel)
				item.OnClick(func() {
					a.selectLevel(i)
					sound.Play(sound.Select)
				})
			}
		})
	}
}

// selectLevel loads a level's starter code; -1 switches to free drawing.
func (a *App) selectLevel(i int) {
	if i < -1 || i >= len(a.levels.Items) {
		return
	}
	if i >= 0 && a.levelSel < 0 {
		a.freeBuf = a.ws.Editor.Buffer.String()
	}
	a.levelSel = i
	a.diagram = nil
	a.ws.ClearError()

	if i < 0 {
		a.level = nil
		buf := a.freeBuf
		if buf == "" {
			buf = freeCode
		}
		a.ws.Editor.Buffer.Set(buf)
		return
	}

	a.level = &a.levels.Items[i]
	a.ws.Editor.Buffer.Set(a.level.Starter)
	a.ws.FocusEditor()
}

// reset restores the current level's starter code, or the free sample.
func (a *App) reset() {
	if a.level != nil {
		a.selectLevel(a.levelSel)
		return
	}
	a.ws.ClearError()
	a.diagram = nil
	a.ws.Bump()
	a.ws.Editor.Buffer.Set(freeCode)
}

func (a *App) saveImage() {
	comp.SaveSVG("flow.svg", a.diagram.SVG(), &a.notice)
}

func (a *App) runCode() {
	a.compile()
	a.ws.Bump()
}
