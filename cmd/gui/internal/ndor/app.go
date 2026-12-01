package ndor

import (
	"io/fs"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/form"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
	ndorlib "github.com/zrcoder/ndor"

	"github.com/zrcoder/ndor/cmd/gui/internal/assets"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

const freeCode = `color "lightgreen"
circle 0, 0, 300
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
		Code:       freeCode,
		DocModule:  "ndor",
		Canvas:     a.canvas,
		OnRun:      a.runCode,
		OnPractice: func(level int) { a.selectLevel(nil, level) },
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

func (a *App) View(c *ui.Context) {
	a.ws.View(c)
	a.hintView(c)

	painting := comp.PaintingActive(c, a.paintUntil)
	if a.painting && !painting {
		sound.Play(sound.Success)
	}
	a.painting = painting
	if painting {
		comp.Painting(c, a.paintImg, a.codeImg)
	}
	a.notice.View(c)
}

func (a *App) canvas(c *ui.Context) {
	painting := comp.PaintingActive(c, a.paintUntil)
	if painting {
		c.After(time.Until(a.paintUntil))
	}
	m := locales.In(c.Locale())
	ui.Themed(c, ui.LightTheme()).WidthPercent(50).Fill().Children(func() {
		ui.Row(c).Fill().Height(40).Children(func() {
			if a.level != nil {
				ui.MenuButton(c, a.level.Name.String(c.Locale()), func(menu *ui.Menu) {
					a.buildLevelMenu(c, menu)
				}).Margin(0, 2, 0, 10)
				form.HelpPopover(c, m.Hint(), a.level.Hint.String(c.Locale()))
				ui.Spacer(c)
				comp.IconButton(c, comp.IconButtonOption{Icon: icon.Must("rotate-ccw"), OnClick: func() { a.reset(c) }})
				if a.levelSel+1 < len(a.levels.Items) {
					comp.IconButton(c, comp.IconButtonOption{Icon: icon.Must("arrow-right"), OnClick: func() { a.selectLevel(c, a.levelSel+1) }})
				}
			} else {
				ui.Spacer(c)
				if !painting && a.result != nil {
					comp.IconButton(c, comp.IconButtonOption{Icon: icon.Must("download"), OnClick: a.saveImage})
				}
			}
		})
		if painting || a.result == nil {
			return
		}
		ui.Box(c).Grow(1).FillWidth().DrawOver(func(p *ui.Painter, r ui.Rect) {
			r.X, r.W = r.X+10, max(r.W-20, 0)
			a.result.Render(p, r)
		})
	})
}

// reset restores the current level or free code.
func (a *App) reset(c *ui.Context) {
	if a.level != nil {
		a.selectLevel(c, a.levelSel)
		return
	}
	a.result = nil
	a.resultSVGData = nil
	a.ws.Editor.Buffer.Set(freeCode)
	c.Invalidate()
}

// buildLevelMenu offers chapters as submenus.
func (a *App) buildLevelMenu(c *ui.Context, menu *ui.Menu) {
	m := locales.In(c.Locale())
	for ch, items := range a.levels.levelGroups() {
		if len(items) == 0 {
			continue
		}
		menu.Submenu(m.Chapter(ch+1), func(sub *ui.Menu) {
			for _, i := range items {
				name := a.levels.Items[i].Name.String(c.Locale())
				if sub.Item(name).Radio(i == a.levelSel).Chosen() && i != a.levelSel {
					sound.Play(sound.Select)
					a.selectLevel(c, i)
				}
			}
		})
	}
}

// selectLevel loads a level's starter code and reference drawing; -1 is free.
func (a *App) selectLevel(c *ui.Context, i int) {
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
		if c != nil {
			c.Invalidate()
		}
		return
	}

	lv := &a.levels.Items[i]
	a.level = lv
	a.ws.Editor.Buffer.Set(lv.Starter)
	if c != nil {
		c.Invalidate()
	}
}

func (a *App) saveImage() { comp.SaveSVG("ndor.svg", a.resultSVGData, &a.notice) }

func (a *App) runCode(c *ui.Context) {
	code := a.ws.Editor.Buffer.String()

	d, lineErr := ndorlib.Compile(code)
	if lineErr != nil {
		a.result = nil
		a.resultSVGData = nil
		a.ws.MakeError(lineErr.Number, lineErr.Msg)
		c.Invalidate()
		return
	}
	a.ws.ClearError()

	a.result = d
	a.resultSVGData = d.SVG()
	a.paintUntil = time.Now().Add(comp.PaintingDuration)
	sound.Play(sound.Swipe)
	c.Invalidate()
}
