package ndor

import (
	"io/fs"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	ndorlib "github.com/zrcoder/ndor"
	"github.com/zrcoder/ndor/cmd/gui/internal/assets"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/icon"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
)

const freeCode = `// spiral

const s = 1024
const n = 512

color "black"

for i in :n {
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
	ws            *comp.Workspace
	result        *ndorlib.Drawing
	resultSVGData []byte
	paintUntil    time.Time
	painting      bool
	paintImg      *ui.Bitmap
	codeImg       *ui.Bitmap
	notice        comp.Notice

	levels   LevelsIndex
	levelSel int // -1 is free drawing
	level    *Level
	freeBuf  string // editor text kept while tutorial mode is on
	hint     comp.Alert
}

func New(fsys fs.FS) *App {
	levels, err := LoadLevels(fsys)
	if err != nil {
		panic(err)
	}
	a := &App{
		paintImg: assets.Bitmap(fsys, "paint.png"),
		codeImg:  assets.Bitmap(fsys, "code.png"),
		levels:   levels,
		levelSel: -1,
	}
	a.ws = comp.NewWorkspace(fsys, comp.WorkspaceConfig{
		Code:      freeCode,
		DocModule: "ndor",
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

	// The painting overlay follows the workspace's Bump, and a timer ends it.
	a.ws.Live(func() {
		painting := comp.PaintingActive(a.paintUntil)
		if a.painting && !painting {
			sound.Play(sound.Success)
		}
		a.painting = painting
		if painting {
			comp.Painting(a.paintImg, a.codeImg)
		}
	})
	a.notice.View()
}

func (a *App) canvas() {
	m := locales.In(ui.Current().Locale())
	painting := comp.PaintingActive(a.paintUntil)
	ui.Themed(ui.LightTheme()).Style(s.Width(s.Percent(50)), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(40)).Children(func() {
			if a.level != nil {
				ui.MenuButton(a.level.Name.String(ui.Current().Locale()), func(menu *ui.Menu) {
					a.buildLevelMenu(menu)
				}).Style(s.Margin(0, 2, 0, 10))
				comp.HelpPopover(m.Hint(), a.level.Hint.String(ui.Current().Locale()))
				ui.Spacer()
				comp.IconButton(comp.IconButtonOption{Icon: icon.Must("rotate-ccw"), OnClick: func() { a.reset() }})
				if a.levelSel+1 < len(a.levels.Items) {
					comp.IconButton(comp.IconButtonOption{Icon: icon.Must("arrow-right"), OnClick: func() { a.selectLevel(a.levelSel + 1) }})
				}
			} else {
				ui.Spacer()
				if a.result != nil && !painting {
					comp.IconButton(comp.IconButtonOption{Icon: icon.Must("download"), OnClick: a.saveImage})
				}
			}
		})
		if painting || a.result == nil {
			return
		}
		ui.Box().Style(s.Grow(1), s.Width(s.Fill)).DrawOver(func(p *ui.Painter, r ui.Rect) {
			r.X, r.W = r.X+10, max(r.W-20, 0)
			a.result.Render(p, r)
		})
	})
}

// Bump triggers a view rebuild.
func (a *App) Bump() { a.ws.Bump() }

// reset restores the current level or free code.
func (a *App) reset() {
	// Use Bump instead of c.Invalidate
	a.Bump()
	if a.level != nil {
		a.selectLevel(a.levelSel)
		return
	}
	a.result = nil
	a.resultSVGData = nil
	a.ws.Editor.Buffer.Set(freeCode)
}

// buildLevelMenu offers chapters as submenus.
func (a *App) buildLevelMenu(menu *ui.Menu) {
	m := locales.In(ui.Current().Locale())
	for ch, items := range a.levels.levelGroups() {
		if len(items) == 0 {
			continue
		}
		menu.Submenu(m.Chapter(ch+1), func(sub *ui.Menu) {
			for _, i := range items {
				name := a.levels.Items[i].Name.String(ui.Current().Locale())
				// OnClick replacement for .Chosen()
				item := sub.Item(name)
				if i == a.levelSel {
					item.Radio(true)
				} else {
					item.Radio(false)
				}
				item.OnClick(func() {
					a.selectLevel(i)
					sound.Play(sound.Select)
				})
			}
		})
	}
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
	a.result, a.resultSVGData = nil, nil
	a.paintUntil = time.Time{}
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
}

// saveImage writes the current drawing to a file.
func (a *App) saveImage() { comp.SaveSVG("ndor.svg", a.resultSVGData, &a.notice) }

func (a *App) runCode() {
	code := a.ws.Editor.Buffer.String()

	d, lineErr := ndorlib.Compile(code)
	if lineErr != nil {
		a.result = nil
		a.resultSVGData = nil
		a.ws.MakeError(lineErr.Number, lineErr.Msg)
		a.Bump()
		return
	}
	a.ws.ClearError()

	a.result = d
	a.resultSVGData = d.SVG()
	a.paintUntil = time.Now().Add(comp.PaintingDuration)
	sound.Play(sound.Swipe)
	a.Bump()
	ui.Current().After(comp.PaintingDuration, a.Bump)
}
