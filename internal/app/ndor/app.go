package ndor

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	ndorlib "github.com/zrcoder/ndor/ndor"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/comp"
	"github.com/zrcoder/ndor/internal/app/locales"
	"github.com/zrcoder/ndor/internal/app/sound"
	"github.com/zrcoder/ndor/internal/core/ndor"
	"github.com/zrcoder/ndor/internal/sketch"
)

const freeCode = `// spiral

const s = 1024
const n = 512

color black

for i in n {
	t := float64(i) / n
	d := t*s*0.4 + 10
	a := math.Pi * 2 * t * 20
	x := math.cos(a) * d
	y := math.sin(a) * d
	r := t * 8
	circle x, y, r
}

fill
`

type App struct {
	ws        *comp.Workspace
	result    *ndor.Drawing
	animTotal int
	animStart time.Time
	notice    comp.Notice

	levels   LevelsIndex
	levelSel int // -1 is free drawing
	level    *Level
	freeBuf  string // editor text kept while tutorial mode is on
	hint     comp.Alert
}

func New() *App {
	levels, err := LoadLevels()
	if err != nil {
		panic(err)
	}
	a := &App{
		levels:   levels,
		levelSel: -1,
	}
	a.ws = comp.NewWorkspace(comp.WorkspaceConfig{
		Code:        freeCode,
		DocModule:   "ndor",
		Completions: comp.NdorCompletions(),
		Canvas:      a.canvas,
		OnRun:       a.runCode,
		OnPractice:  a.selectLevel,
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

// Bump triggers a view rebuild.
func (a *App) Bump() { a.ws.Bump() }

// reset restores the current level or free code.
func (a *App) reset() {
	a.Bump()
	if a.level != nil {
		a.selectLevel(a.levelSel)
		return
	}
	a.result = nil
	a.animTotal, a.animStart = 0, time.Time{}
	a.ws.Editor.Buffer.Set(freeCode)
}

func (a *App) runCode() {
	if !a.compile() {
		a.Bump()
		return
	}
	sound.Play(sound.Swipe)
	a.Bump()
}

// redraw draws the current code again, as when the app starts or stops drawing by sketch.
func (a *App) redraw() {
	if a.result == nil {
		return
	}
	a.compile()
	a.Bump()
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
	a.Bump()
}

// compile runs the code and records its drawing.
func (a *App) compile() bool {
	code := a.ws.Editor.Buffer.String()

	d, lineErr := ndorlib.Compile(code)
	if lineErr != nil {
		a.result = nil
		a.animTotal, a.animStart = 0, time.Time{}
		a.ws.MakeError(lineErr.Number, lineErr.Msg)
		return false
	}
	a.ws.ClearError()

	a.result = d
	a.replay()
	return true
}

// replay restarts the step-by-step playback of the current drawing.
func (a *App) replay() {
	if a.result == nil {
		return
	}
	a.animTotal = a.result.Steps()
	a.animStart = time.Time{}
	a.Bump()
}

func (a *App) canvas() {
	comp.Canvas(func() {
		if a.result != nil {
			ui.Box().Style(s.Grow(1), s.Width(s.Fill)).DrawOver(func(p *ui.Painter, r ui.Rect) {
				r.X, r.W = r.X+10, max(r.W-20, 0)
				if a.animTotal > 0 && comp.ShowProcess.Peek() {
					if n, done := comp.AnimateSteps(a.animTotal, &a.animStart, p.Now()); !done {
						a.result.RenderSteps(p, r, n)
						p.AnimationFrame()
						return
					}
				}
				a.result.Render(p, r)
			})
		}
		bar := comp.LevelBarOption{Menu: a.buildLevelMenu, Reset: a.reset}
		if a.level != nil {
			loc := ui.Current().Locale()
			bar.Name, bar.Hint = a.level.Name.String(loc), a.level.Hint.String(loc)
			if a.levelSel+1 < len(a.levels.Items) {
				bar.Next = func() { a.selectLevel(a.levelSel + 1) }
			}
		}
		comp.LevelBar(bar)
		if a.level == nil && a.result != nil {
			comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("download"), OnClick: a.saveImage}).
				Style(s.Position(s.Absolute), s.Top(8), s.Right(8), s.Margin(0))
			comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("rotate-ccw"), OnClick: a.replay}).
				Style(s.Position(s.Absolute), s.Top(8), s.Right(48), s.Margin(0))
		}
	})
}

// buildLevelMenu offers chapters as submenus.
func (a *App) buildLevelMenu(menu *ui.Menu) {
	comp.LevelsMenu(menu, a.levels.Groups(), a.levelSel,
		func(i int) string { return a.levels.Items[i].Name.String(ui.Current().Locale()) },
		func(i int) {
			a.selectLevel(i)
			sound.Play(sound.Select)
		})
}

// selectLevel loads a level's starter code and reference drawing; -1 is free.
func (a *App) selectLevel(i int) {
	if i < -1 || i >= len(a.levels.Items) {
		return
	}
	if i >= 0 && a.levelSel < 0 {
		a.freeBuf = a.ws.Editor.Buffer.String()
	}
	a.levelSel = i
	a.result = nil
	a.animTotal, a.animStart = 0, time.Time{}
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

	lv := &a.levels.Items[i]
	a.level = lv
	a.ws.Editor.Buffer.Set(lv.Starter)
	a.ws.Editor.GoTo(lv.Cursor.Pos())
	a.ws.FocusEditor()
}

// saveImage writes the current drawing to a file.
func (a *App) saveImage() { comp.SaveSVG("ndor.svg", a.result.SVG(sketch.On()), &a.notice) }
