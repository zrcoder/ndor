package turtle

import (
	"io/fs"
	"strings"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/form"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/assets"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
	"github.com/zrcoder/ndor/cmd/gui/internal/playback"
	turtlelib "github.com/zrcoder/ndor/internal/turtle"
)

const freeCode = `color "lightgreen"
width 3
for range 4 {
    step 10
    right 90
}
`

type App struct {
	fsys          fs.FS
	ws            *comp.Workspace
	prog          *turtlelib.Program
	resultSVGData []byte
	gopher        []*ui.Bitmap // walk frames; frame 0 is the idle pose
	animStart     time.Time
	stepTimer     time.Time
	steps         int
	notice        comp.Notice

	index    Index
	levelSel int // -1 is free drawing
	cfg      *Config
	solution string
	guide    *turtlelib.Program // chapter 2's dashed solution trail
	freeBuf  string             // editor text kept while tutorial mode is on
	finished bool
	hint     comp.Alert
	result   result
}

// New builds a turtle app in free-drawing mode; the toggle switches to tutorial.
func New(fsys fs.FS) *App {
	index, err := LoadIndex(fsys)
	if err != nil {
		panic(err)
	}
	a := &App{
		fsys:     fsys,
		index:    index,
		levelSel: -1,
		gopher:   assets.SpriteSheet(fsys, "turtle_pen.png", 4, 64),
		prog:     turtlelib.New(),
	}
	a.ws = comp.NewWorkspace(fsys, comp.WorkspaceConfig{
		Code:       freeCode,
		DocModule:  "turtle",
		Canvas:     a.canvas,
		OnRun:      a.runCode,
		OnPractice: func(level int) { a.selectLevel(nil, level) },
		OnHelp: func() {
			if a.cfg != nil {
				a.hint.Open()
			} else {
				a.ws.Docs()
			}
		},
	})
	return a
}

func (a *App) View(c *ui.Context) {
	a.ws.View(c)
	a.hintView(c)
	a.resultView(c)
	a.notice.View(c)
}

// selectLevel loads one level and its code; -1 switches to free drawing.
func (a *App) selectLevel(c *ui.Context, i int) {
	if i < -1 || i >= len(a.index.Levels) {
		return
	}
	if i >= 0 && a.levelSel < 0 {
		a.freeBuf = a.ws.Editor.Buffer.String()
	}
	a.levelSel = i
	a.finished = false
	a.resultSVGData = nil
	a.result.Close()
	a.ws.ClearError()

	if i < 0 {
		a.cfg, a.solution, a.guide = nil, "", nil
		buf := a.freeBuf
		if buf == "" {
			buf = freeCode
		}
		a.ws.Editor.Buffer.Set(buf)
		a.prog = turtlelib.New()
		if c != nil {
			c.Invalidate()
		}
		return
	}

	cfg, starter, solution, err := LoadLevel(a.fsys, a.index.Levels[i])
	if err != nil {
		a.cfg, a.guide = nil, nil
		a.prog = turtlelib.New()
		if c != nil {
			c.Invalidate()
		}
		return
	}
	a.cfg, a.solution = &cfg, solution
	a.guide = a.solutionGuide()
	a.ws.Editor.Buffer.Set(starter)
	a.ws.Editor.GoTo(cfg.Cursor.pos())
	a.ws.FocusEditor()
	a.prog = a.newProgram()
	if c != nil {
		c.Invalidate()
	}
}

// solutionGuide returns chapter 2's solution trail, pre-run; other
// chapters show no dashed guide.
func (a *App) solutionGuide() *turtlelib.Program {
	if !strings.HasPrefix(a.index.Levels[a.levelSel], "2.") {
		return nil
	}
	g, err := turtlelib.CompileLevel(a.solution, a.cfg.Level)
	if err != nil {
		return nil
	}
	for !g.Done() {
		g.Advance()
	}
	return g
}

// newProgram returns the level's turtle with its dashed solution guide.
func (a *App) newProgram() *turtlelib.Program {
	if a.cfg == nil {
		return turtlelib.New()
	}
	p := turtlelib.NewLevel(a.cfg.Level)
	if a.guide != nil {
		p.SetGhost(a.guide)
	}
	return p
}

// levelGroups returns level indexes grouped by chapter, from each level id's
// leading digit: 101 is chapter one, 201 is chapter two.
func (a *App) levelGroups() [][]int {
	return comp.LevelGroups(len(a.index.Levels), func(i int) string { return a.index.Levels[i] })
}

// buildLevelMenu offers chapters as submenus, marking the current choice.
func (a *App) buildLevelMenu(c *ui.Context, menu *ui.Menu) {
	m := locales.In(c.Locale())
	for ch, levels := range a.levelGroups() {
		if len(levels) == 0 {
			continue
		}
		menu.Submenu(m.Chapter(ch+1), func(sub *ui.Menu) {
			for _, i := range levels {
				if sub.Item(a.index.Levels[i]).Radio(i == a.levelSel).Chosen() && i != a.levelSel {
					sound.Play(sound.Select)
					a.selectLevel(c, i)
				}
			}
		})
	}
}

// reset restores the current level's starter code and canvas, or free code.
func (a *App) reset(c *ui.Context) {
	if a.cfg != nil {
		a.selectLevel(c, a.levelSel)
		return
	}
	a.ws.Editor.Buffer.Set(freeCode)
	a.prog = turtlelib.New()
	a.resultSVGData = nil
	c.Invalidate()
}

func (a *App) loadSolution(c *ui.Context) {
	if a.solution == "" {
		return
	}
	a.ws.Editor.Buffer.Set(a.solution)
	c.Invalidate()
}

func (a *App) canvas(c *ui.Context) {
	m := locales.In(c.Locale())
	ui.Themed(c, ui.LightTheme()).WidthPercent(50).Fill().Children(func() {
		// The grid fills the whole half; the toolbar floats over its top.
		ui.Box(c).Fill().Background(ui.RGB(255, 255, 255)).DrawOver(func(p *ui.Painter, r ui.Rect) {
			a.tickStep(c, p)
			// Idle shows frame 0; playback cycles walk frames by time.
			frame := 0
			if !a.prog.Done() {
				frame = playback.Frame(p.Now(), a.animStart, len(a.gopher))
			}
			a.prog.Draw(p, r, a.gopher[frame])
		})
		ui.Row(c).Absolute().Top(0).Left(0).Right(0).Height(48).Children(func() {
			if a.cfg != nil {
				ui.MenuButton(c, a.index.Levels[a.levelSel], func(menu *ui.Menu) {
					a.buildLevelMenu(c, menu)
				}).Margin(0, 2, 0, 10)
				form.HelpPopover(c, m.Hint(), a.cfg.Hint.String(c.Locale()))
			}
			ui.Spacer(c)
			if a.prog.Done() && a.resultSVGData != nil {
				comp.IconButton(c, comp.IconButtonOption{Icon: icon.Must("download"), OnClick: a.saveImage})
			}
			if a.cfg != nil {
				comp.IconButton(c, comp.IconButtonOption{Icon: icon.Must("rotate-ccw"), OnClick: func() { a.reset(c) }})
			}
		})
	})
}

func (a *App) saveImage() { comp.SaveSVG("turtle.svg", a.resultSVGData, &a.notice) }

// runCode compiles the editor's xgo code and starts playback.
func (a *App) runCode(c *ui.Context) {
	code := a.ws.Editor.Buffer.String()
	if a.cfg == nil {
		a.runFree(c, code)
		return
	}
	p, lineErr := turtlelib.CompileLevel(code, a.cfg.Level)
	if lineErr != nil {
		a.prog = a.newProgram()
		a.ws.MakeError(lineErr.Number, lineErr.Msg)
		c.Invalidate()
		return
	}
	a.ws.ClearError()
	a.prog = p
	if a.guide != nil {
		p.SetGhost(a.guide)
	}
	a.steps = 0
	a.finished = false
	a.animStart = time.Now()
	a.stepTimer = time.Now().Add(-playback.StepDelay)
	if p.Done() {
		a.finish(c)
	} else {
		c.Invalidate()
	}
}

func (a *App) runFree(c *ui.Context, code string) {
	prog, err := turtlelib.Compile(code)
	if err != nil {
		a.prog = turtlelib.New()
		a.resultSVGData = nil
		a.ws.MakeError(err.Number, err.Msg)
		c.Invalidate()
		return
	}
	a.ws.ClearError()
	a.prog = prog
	a.resultSVGData = nil
	a.steps = 0
	a.animStart = time.Now()
	a.stepTimer = time.Now().Add(-playback.StepDelay)
	if prog.Done() {
		a.resultSVGData = prog.SVG()
		sound.Play(sound.Success)
	}
	c.Invalidate()
}

// tickStep applies one queued operation per frame.
func (a *App) tickStep(c *ui.Context, p *ui.Painter) {
	if a.prog.Done() || a.hint.IsOpen() {
		return
	}
	if !a.stepTimer.IsZero() && p.Now().Sub(a.stepTimer) < playback.StepDelay {
		p.AnimationFrame()
		return
	}

	a.prog.Advance()
	a.stepTimer = p.Now()

	if a.prog.Done() {
		if a.cfg == nil {
			a.resultSVGData = a.prog.SVG()
			sound.Play(sound.Success)
			c.Invalidate() // rebuild the view so the download button appears
		} else {
			a.finish(c)
		}
		return
	}
	a.steps++
	playback.TickSound(a.steps)
	p.AnimationFrame()
}

func (a *App) finish(c *ui.Context) {
	if a.finished {
		return
	}
	a.finished = true
	m := locales.In(c.Locale())
	switch {
	case a.prog.Stopped():
		a.result.show(feedback.ToneDanger, m.StatusBlocked(), 0)
		sound.Play(sound.Error)
	case !a.prog.AllCollected():
		a.result.show(feedback.ToneWarning, m.StatusIncomplete(), 0)
		sound.Play(sound.Warning)
	default:
		n := 1
		if a.prog.Steps() <= a.cfg.Limits.Steps {
			n++
		}
		if a.prog.Lines() <= a.cfg.Limits.Lines {
			n++
		}
		a.result.show(feedback.ToneSuccess, m.StatusPassed(), n)
		sound.Play(sound.Success)
	}
	c.Invalidate()
}
