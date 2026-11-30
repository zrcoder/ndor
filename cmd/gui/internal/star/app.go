// Package star is the turtle-based level game for learning to program.
package star

import (
	"io/fs"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/form"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/assets"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
	"github.com/zrcoder/ndor/cmd/gui/internal/playback"
	turtlelib "github.com/zrcoder/ndor/internal/turtle"
)

type App struct {
	fsys                 fs.FS
	ws                   *comp.Workspace
	index                Index
	levelSel             int
	cfg                  *Config
	solution             string
	prog                 *turtlelib.Program
	gopher               []*ui.Bitmap
	steps                int
	animStart, stepTimer time.Time
	finished             bool
	hint                 comp.Alert
	result               result
}

// New builds the star app; only the top-level list is read here.
func New(fsys fs.FS) *App {
	index, err := LoadIndex(fsys)
	if err != nil {
		panic(err)
	}
	a := &App{
		fsys:   fsys,
		index:  index,
		gopher: assets.SpriteSheet(fsys, "turtle_pen.png", 4, 64),
	}
	a.ws = comp.NewWorkspace(fsys, comp.WorkspaceConfig{
		Canvas: a.canvas,
		OnRun:  a.runCode,
		OnHelp: a.showHint,
	})
	a.selectLevel(nil, 0)
	return a
}

func (a *App) View(c *ui.Context) {
	a.ws.View(c)
	a.hintView(c)
	a.resultView(c)
}

// showHint opens the current level's hint alert from the help button.
func (a *App) showHint() {
	if a.cfg != nil {
		a.hint.Open()
	}
}

// selectLevel loads one level and its code on demand.
func (a *App) selectLevel(c *ui.Context, i int) {
	if i < 0 || i >= len(a.index.Levels) {
		return
	}
	a.levelSel = i
	a.finished = false
	cfg, starter, solution, err := LoadLevel(a.fsys, a.index.Levels[i])
	if err != nil {
		a.cfg = nil
		a.prog = turtlelib.New()
		if c != nil {
			c.Invalidate()
		}
		return
	}
	a.cfg, a.solution = &cfg, solution
	a.ws.Editor.Buffer.Set(starter)
	a.ws.Editor.GoTo(cfg.Cursor.pos())
	a.ws.ClearError()
	a.ws.FocusEditor()
	a.prog = turtlelib.NewLevel(cfg.Level)
	if c != nil {
		c.Invalidate()
	}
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
	ui.Themed(c, ui.LightTheme()).Fill().Children(func() {
		ui.Column(c).Fill().Children(func() {
			ui.Row(c).Fill().Height(48).Children(func() {
				ui.MenuButton(c, a.index.Levels[a.levelSel], func(menu *ui.Menu) {
					for i, id := range a.index.Levels {
						if menu.Item(id).Chosen() && i != a.levelSel {
							sound.Play(sound.Select)
							a.selectLevel(c, i)
						}
					}
				}).Margin(0, 2, 0, 10)
				if a.cfg != nil {
					hint := a.cfg.Hint.String(c.Locale())
					form.HelpPopover(c, m.Hint(), hint)
				}
			})
			ui.Box(c).Grow(1).FillWidth().DrawOver(func(p *ui.Painter, r ui.Rect) {
				a.tickStep(c, p)
				frame := 0
				if !a.prog.Done() {
					frame = playback.Frame(p.Now(), a.animStart, len(a.gopher))
				}
				a.prog.Draw(p, r, a.gopher[frame])
			})
		})
	})
}

func (a *App) runCode(c *ui.Context) {
	if a.cfg == nil {
		return
	}
	p, lineErr := turtlelib.CompileLevel(a.ws.Editor.Buffer.String(), a.cfg.Level)
	if lineErr != nil {
		a.prog = turtlelib.NewLevel(a.cfg.Level)
		a.ws.MakeError(lineErr.Number, lineErr.Msg)
		c.Invalidate()
		return
	}
	a.ws.ClearError()
	a.prog = p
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
		a.finish(c)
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
		a.result.show(feedback.ToneDanger, m.StatusBlocked(), "", 0)
		sound.Play(sound.Error)
	case !a.prog.AllCollected():
		a.result.show(feedback.ToneWarning, m.StatusIncomplete(), "", 0)
		sound.Play(sound.Warning)
	default:
		n := 1
		if a.prog.Steps() <= a.cfg.Limits.Steps {
			n++
		}
		if a.prog.Lines() <= a.cfg.Limits.Lines {
			n++
		}
		a.result.show(feedback.ToneSuccess, m.StatusPassed(), "", n)
		sound.Play(sound.Success)
	}
	c.Invalidate()
}
