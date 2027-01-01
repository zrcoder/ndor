package turtle

import (
	"math/rand/v2"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	turtlelib "github.com/zrcoder/ndor/internal/core/turtle"

	"github.com/zrcoder/ndor/internal/sketch"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/comp"
	"github.com/zrcoder/ndor/internal/app/locales"
	"github.com/zrcoder/ndor/internal/app/sound"
)

const freeCode = `func branch(size, ratio, angle float64, iterations int) {
	color black
	// Branch length also sets line width; thinner branches draw thinner strokes.
	width size
	pen down
	step size
	pen up

	if iterations > 0 {
		left angle
		branch size*ratio, ratio, angle, iterations-1

		right angle*2
		branch size*ratio, ratio, angle, iterations-1

		left angle
	}

	step -size
}

branch 12, 0.7, 30, 5
`

type App struct {
	ws        *comp.Workspace
	prog      *turtlelib.Program
	gopher    []*ui.Bitmap // walk frames; frame 0 is the idle pose
	animStart time.Time
	stepTimer time.Time
	steps     int
	notice    comp.Notice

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
func New() *App {
	index, err := LoadIndex()
	if err != nil {
		panic(err)
	}
	a := &App{
		index:    index,
		levelSel: -1,
		gopher:   assets.SpriteSheet("turtle_pen.png", 4, 64),
		prog:     turtlelib.New(),
	}
	a.ws = comp.NewWorkspace(comp.WorkspaceConfig{
		Code:        freeCode,
		DocModule:   "turtle",
		Completions: comp.TurtleCompletions(),
		Canvas:      a.canvas,
		OnRun:       a.runCode,
		OnPractice:  a.selectLevel,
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

func (a *App) View() {
	a.ws.View()
	a.hintView()
	a.resultView()
	a.notice.View()
}

// hintView shows the current level's hint with a key button that fills in the
// reference solution.
func (a *App) hintView() {
	a.hint.WatchClose()
	ui.Show(a.hint.IsOpen, func() {
		if a.cfg == nil {
			return
		}
		m := locales.In(ui.Current().Locale())
		a.hint.View(comp.ToneInfo, m.Hint(), a.cfg.Hint.String(ui.Current().Locale()), func(close func()) {
			alertIcon(m.Solution(), "key-round").OnClick(func() {
				a.loadSolution()
				close()
			})
		})
	})
}

// loadSolution fills the editor with the level's solution.
func (a *App) loadSolution() {
	if a.solution == "" {
		return
	}
	a.ws.Editor.Buffer.Set(a.solution)
}

// canvas draws the turtle graphics.
func (a *App) canvas() {
	m := locales.In(ui.Current().Locale())
	ui.Themed(comp.SketchTheme(ui.LightTheme())).Style(s.Width(s.Percent(50)), s.Height(s.Fill)).Children(func() {
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Background(s.RGB(255, 255, 255))).DrawOver(func(p *ui.Painter, r ui.Rect) {
			a.tickStep(p)
			// Idle shows frame 0; playback cycles walk frames by time.
			frame := 0
			if !a.prog.Done() {
				frame = playbackFrame(p.Now(), a.animStart, len(a.gopher))
			}
			a.prog.Draw(p, r, a.gopher[frame])
		})
		ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(48)).Children(func() {
			if a.cfg != nil {
				ui.MenuButton(a.index.Levels[a.levelSel], func(menu *ui.Menu) {
					a.buildLevelMenu(menu)
				}).Style(s.Margin(0, 2, 0, 10))
				comp.HelpPopover(m.Hint(), a.cfg.Hint.String(ui.Current().Locale()))
				ui.Spacer()
				comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("rotate-ccw"), OnClick: func() { a.reset() }})
				if a.levelSel+1 < len(a.index.Levels) {
					comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("arrow-right"), OnClick: func() { a.selectLevel(a.levelSel + 1) }})
				}
			} else {
				ui.Spacer()
			}
		})
		if a.cfg == nil && a.prog.Done() && a.prog.HasDrawing() {
			comp.IconButton(comp.IconButtonOption{Icon: assets.Icon("download"), OnClick: a.saveImage}).
				Style(s.Position(s.Absolute), s.Top(8), s.Right(8), s.Margin(0))
		}
	})
}

// tickStep applies one queued operation per frame.
func (a *App) tickStep(p *ui.Painter) {
	if a.prog.Done() || a.hint.IsOpen() {
		return
	}
	now := p.Now()
	if a.animStart.IsZero() {
		a.animStart = now
		a.stepTimer = now.Add(-stepDelay)
	}
	if now.Sub(a.stepTimer) < stepDelay {
		p.AnimationFrame()
		return
	}

	a.prog.Advance()
	a.stepTimer = now

	if a.prog.Done() {
		if a.cfg == nil {
			sound.Play(sound.Success)
		} else {
			a.finish()
		}
		a.ws.Bump()
		return
	}
	a.steps++
	tickSound(a.steps)
	p.AnimationFrame()
}

// playbackFrame returns the sprite frame to draw, never a negative index.
func playbackFrame(now, start time.Time, count int) int {
	if count <= 0 {
		return 0
	}
	return max(0, int(now.Sub(start)/gopherFrameDur)) % count
}

// buildLevelMenu offers chapters as submenus, marking the current choice.
func (a *App) buildLevelMenu(menu *ui.Menu) {
	comp.LevelsMenu(menu, a.levelGroups(), a.levelSel,
		func(i int) string { return a.index.Levels[i] },
		func(i int) {
			a.selectLevel(i)
			tickSound(1)
		})
}

// levelGroups returns level indexes grouped by chapter, from each level id's
// leading digit: 101 is chapter one, 201 is chapter two.
func (a *App) levelGroups() [][]int {
	return comp.LevelGroups(len(a.index.Levels), func(i int) string { return a.index.Levels[i] })
}

// tickSound plays a note every few steps so dense moves do not turn into a buzz.
func tickSound(steps int) {
	if steps > 0 && steps%stepSoundEvery == 0 {
		sound.PlayNote(stepNotes[rand.IntN(len(stepNotes))])
	}
}

// reset restores the current level's starter code and canvas, or free code.
func (a *App) reset() {
	if a.cfg != nil {
		a.selectLevel(a.levelSel)
		return
	}
	a.ws.Editor.Buffer.Set(freeCode)
	a.prog = turtlelib.New()
}

// selectLevel loads one level and its code; -1 switches to free drawing.
func (a *App) selectLevel(i int) {
	if i < -1 || i >= len(a.index.Levels) {
		return
	}
	if i >= 0 && a.levelSel < 0 {
		a.freeBuf = a.ws.Editor.Buffer.String()
	}
	a.levelSel = i
	a.finished = false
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
		return
	}

	cfg, starter, solution, err := LoadLevel(a.index.Levels[i])
	if err != nil {
		a.cfg, a.guide = nil, nil
		a.prog = turtlelib.New()
		return
	}
	a.cfg, a.solution = &cfg, solution
	a.guide = a.solutionGuide()
	a.ws.Editor.Buffer.Set(starter)
	a.ws.Editor.GoTo(cfg.Cursor.Pos())
	a.ws.FocusEditor()
	a.prog = a.newProgram()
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

// saveImage writes the current drawing to a file.
func (a *App) saveImage() { comp.SaveSVG("turtle.svg", a.prog.SVG(sketch.On()), &a.notice) }

// runCode compiles the editor's xgo code and starts playback.
func (a *App) runCode() {
	code := a.ws.Editor.Buffer.String()
	if a.cfg == nil {
		a.runFree(code)
		return
	}
	p, lineErr := turtlelib.CompileLevel(code, a.cfg.Level)
	if lineErr != nil {
		a.prog = a.newProgram()
		a.ws.MakeError(lineErr.Number, lineErr.Msg)
		return
	}
	a.startRun(p)
	if p.Done() {
		a.finish()
		a.ws.Bump()
	}
}

func (a *App) runFree(code string) {
	prog, err := turtlelib.Compile(code)
	if err != nil {
		a.prog = turtlelib.New()
		a.ws.MakeError(err.Number, err.Msg)
		return
	}
	a.startRun(prog)
	if prog.Done() {
		sound.Play(sound.Success)
		a.ws.Bump()
	}
}

// startRun clears errors and playback state for p.
func (a *App) startRun(p *turtlelib.Program) {
	a.ws.ClearError()
	a.prog = p
	if a.guide != nil {
		p.SetGhost(a.guide)
	}
	a.steps, a.finished = 0, false
	a.animStart, a.stepTimer = time.Time{}, time.Time{}
	if !p.Done() {
		a.ws.Bump()
	}
}

const (
	stepDelay      = 30 * time.Millisecond
	gopherFrameDur = 65 * time.Millisecond
	stepSoundEvery = 10
)

// stepNotes spans three octaves of the C major pentatonic, so random picks
// still sound consonant.
var stepNotes = [15]float64{
	261.63, 293.66, 329.63, 392.00, 440.00,
	523.25, 587.33, 659.25, 783.99, 880.00,
	1046.50, 1174.66, 1318.51, 1567.98, 1760.00,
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

// finish shows the level-end feedback.
func (a *App) finish() {
	c := ui.Current()
	a.finished = true
	m := locales.In(c.Locale())
	switch {
	case a.prog.Stopped():
		a.result.show(comp.ToneDanger, m.StatusBlocked(), 0)
		sound.Play(sound.Error)
	case !a.prog.AllCollected():
		a.result.show(comp.ToneWarning, m.StatusIncomplete(), 0)
		sound.Play(sound.Warning)
	default:
		n := 1
		if a.prog.Steps() <= a.cfg.Limits.Steps {
			n++
		}
		if a.prog.Lines() <= a.cfg.Limits.Lines {
			n++
		}
		a.result.show(comp.ToneSuccess, m.StatusPassed(), n)
		sound.Play(sound.Success)
	}
}
