package turtle

import (
	"io/fs"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/assets"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/playback"
	turtleexamples "github.com/zrcoder/ndor/internal/examples/turtle"
	turtlelib "github.com/zrcoder/ndor/internal/turtle"
)

type App struct {
	ws            *comp.Workspace
	prog          *turtlelib.Program
	resultSVGData []byte
	gopher        []*ui.Bitmap // walk frames; frame 0 is the idle pose
	animStart     time.Time
	stepTimer     time.Time
	steps         int
	notice        comp.Notice
}

// New builds a turtle app.
func New(fsys fs.FS) *App {
	a := &App{
		gopher: assets.SpriteSheet(fsys, "turtle_pen.png", 4, 64),
		prog:   turtlelib.New(),
	}
	a.ws = comp.NewWorkspace(fsys, comp.WorkspaceConfig{
		Code: `color "lightgreen"
width 3
for range 4 {
    step 10
    right 90
}
`,
		ExampleNames: turtleexamples.DefaultNames,
		Examples:     turtleexamples.Default,
		DocModule:    "turtle",
		Canvas:       a.canvas,
		OnRun:        a.runXGoCode,
	})
	return a
}

func (a *App) View(c *ui.Context) {
	a.ws.View(c)
	a.notice.View(c)
}

func (a *App) canvas(c *ui.Context) {
	ui.Themed(c, ui.LightTheme()).WidthPercent(50).Fill().Children(func() {
		ui.Row(c).Fill().Height(40).Children(func() {
			ui.Spacer(c)
			if a.prog.Done() && a.resultSVGData != nil {
				comp.IconButton(c, comp.IconButtonOption{Icon: icon.Must("download"), OnClick: a.saveImage})
			}
		})
		ui.Box(c).Grow(1).FillWidth().Background(ui.RGB(255, 255, 255)).DrawOver(func(p *ui.Painter, r ui.Rect) {
			a.tickStep(c, p)
			// Idle shows frame 0; playback cycles walk frames by time.
			frame := 0
			if !a.prog.Done() {
				frame = playback.Frame(p.Now(), a.animStart, len(a.gopher))
			}
			a.prog.Draw(p, r, a.gopher[frame])
		})
	})
}

func (a *App) saveImage() { comp.SaveSVG("turtle.svg", a.resultSVGData, &a.notice) }

// runXGoCode compiles the editor's xgo code and starts playback.
func (a *App) runXGoCode(c *ui.Context) {
	prog, err := turtlelib.Compile(a.ws.Editor.Buffer.String())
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
	if a.prog.Done() {
		a.resultSVGData = a.prog.SVG()
		sound.Play(sound.Success)
	}
	a.steps = 0
	a.animStart = time.Now()
	a.stepTimer = time.Now().Add(-playback.StepDelay)
	c.Invalidate()
}

// tickStep applies one queued operation per frame.
func (a *App) tickStep(c *ui.Context, p *ui.Painter) {
	if a.prog.Done() {
		return
	}
	if !a.stepTimer.IsZero() && p.Now().Sub(a.stepTimer) < playback.StepDelay {
		p.AnimationFrame()
		return
	}

	a.prog.Advance()
	a.stepTimer = p.Now()

	if a.prog.Done() {
		a.resultSVGData = a.prog.SVG()
		sound.Play(sound.Success)
		c.Invalidate() // rebuild the view so the download button appears
		return
	}
	a.steps++
	playback.TickSound(a.steps)
	p.AnimationFrame()
}
