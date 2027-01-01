package flow

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	flowlib "github.com/zrcoder/ndor/flow"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/comp"
	"github.com/zrcoder/ndor/internal/app/locales"
	"github.com/zrcoder/ndor/internal/app/sound"
	"github.com/zrcoder/ndor/internal/core/flow"
	"github.com/zrcoder/ndor/internal/sketch"
)

const freeCode = `a := node("Push")
b := node("Tests pass?").shape(diamond)
c := node("Deploy")
d := node("Fix")

link a, b
link b, c, "Yes"
link b, d, "No"
`

// App is the flow workspace: code on the right, the diagram on the left.
type App struct {
	ws      *comp.Workspace
	diagram *flow.Diagram
	notice  comp.Notice

	levels   LevelsIndex
	levelSel int // -1 is free drawing
	level    *Level
	freeBuf  string // editor text kept while tutorial mode is on
	hint     comp.Alert
}

// New creates a flow app.
func New() *App {
	levels, err := LoadLevels()
	if err != nil {
		panic(err)
	}
	a := &App{levels: levels, levelSel: -1}
	a.ws = comp.NewWorkspace(comp.WorkspaceConfig{
		Code:        freeCode,
		DocModule:   "flow",
		Canvas:      a.canvas,
		OnRun:       a.runCode,
		OnPractice:  a.selectLevel,
		Completions: comp.FlowCompletions(),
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
	comp.WatchSketch(a.redraw)
	a.ws.View()
	a.hintView()
	a.notice.View()
}

// hintView shows the current level's hint with a key button that fills in the
// reference solution.
func (a *App) hintView() {
	a.hint.WatchClose()
	ui.Show(a.hint.IsOpen, func() {
		if a.level == nil {
			return
		}
		m, lv := locales.In(ui.Current().Locale()), a.level
		a.hint.View(comp.ToneInfo, m.Hint(), lv.Hint.String(ui.Current().Locale()), func(close func()) {
			comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("key-round"), Label: m.Solution(), OnClick: func() {
				a.useSolution()
				close()
			}})
		})
	})
}

// useSolution fills the editor with the level's reference solution.
func (a *App) useSolution() {
	if a.level == nil {
		return
	}
	a.ws.Editor.Buffer.Set(a.level.Solution)
	a.ws.Bump()
}

// redraw lays the diagram out again, as when the app starts or stops drawing in the sketch style: the
// diagram is measured in the font it is drawn in.
func (a *App) redraw() {
	if a.diagram == nil {
		return
	}
	a.compile()
	a.ws.Bump()
}

func (a *App) canvas() {
	m := locales.In(ui.Current().Locale())
	ui.Themed(comp.SketchTheme(ui.LightTheme())).Style(s.Width(s.Percent(50)), s.Height(s.Fill)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			a.diagram.View()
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
				return
			}
			comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("rotate-ccw"), OnClick: a.reset})
			if a.levelSel+1 < len(a.levels.Items) {
				comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("arrow-right"), OnClick: func() { a.selectLevel(a.levelSel + 1) }})
			}
		})
		if a.level == nil && a.diagram != nil {
			comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("download"), OnClick: a.saveImage}).
				Style(s.Position(s.Absolute), s.Top(8), s.Right(8), s.Margin(0))
		}
	})
}

// selectLevel loads a level's starter code; -1 switches to free drawing.

// buildLevelMenu offers chapters as submenus, marking the current choice.
func (a *App) buildLevelMenu(menu *ui.Menu) {
	comp.LevelsMenu(menu, a.levels.levelGroups(), a.levelSel,
		func(i int) string { return a.levels.Items[i].Name.String(ui.Current().Locale()) },
		func(i int) {
			a.selectLevel(i)
			sound.Play(sound.Select)
		})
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
	a.ws.Editor.GoTo(a.level.Cursor.Pos())
	a.ws.FocusEditor()
}

func (a *App) saveImage() {
	comp.SaveSVG("flow.svg", a.diagram.SVG(sketch.On()), &a.notice)
}

func (a *App) runCode() {
	a.compile()
	a.ws.Bump()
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
