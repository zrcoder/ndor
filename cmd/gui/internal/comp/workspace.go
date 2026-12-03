package comp

import (
	"io/fs"

	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/zrcoder/ndor/cmd/gui/internal/assets"
)

// WorkspaceConfig configures the shared workspace shell.
type WorkspaceConfig struct {
	Code       string
	DocModule  string
	Canvas     func(c *ui.Context)
	OnRun      func(c *ui.Context)
	OnPractice func(level int) // fired on tutorial toggle: 0 to enter, -1 to leave
	OnHelp     func()          // replaces opening the docs, e.g. with a level hint
}

// Workspace lays out the canvas, code editor, help dialog and floating buttons.
type Workspace struct {
	Editor       *editor.State
	cfg          WorkspaceConfig
	help         *Help
	copyBtn      *CopyButton
	helpImg      *ui.Bitmap
	runImg       *ui.Bitmap
	errLine      int
	errMsg       string
	errVer       uint64
	focusEditor  bool
	settingsOpen bool
	practice     bool
}

// NewWorkspace creates a workspace.
func NewWorkspace(fsys fs.FS, cfg WorkspaceConfig) *Workspace {
	w := &Workspace{
		cfg:     cfg,
		helpImg: assets.Bitmap(fsys, "teacher_labeled.png"),
		runImg:  assets.Bitmap(fsys, "gopher_labeled.png"),
	}
	w.Editor = &editor.State{
		Buffer:       editor.NewBuffer(cfg.Code),
		Indent:       editor.IndentDetect,
		GutterDigits: 2,
		Label:        "Code",
	}
	w.Editor.Buffer.SetLanguage(editor.LanguageNamed("c"))

	w.help = NewHelp(HelpConfig{
		LoadDoc: assets.DocLoader(fsys, cfg.DocModule),
	})

	w.copyBtn = NewCopyButton(func() string { return w.Editor.Buffer.String() })
	return w
}

// Docs opens the help document modal.
func (w *Workspace) Docs() { w.help.Open() }

// openHelp runs the help button action: the app's own when it has one.
func (w *Workspace) openHelp() {
	if w.cfg.OnHelp != nil {
		w.cfg.OnHelp()
		return
	}
	w.help.Open()
}

// FocusEditor focuses the code editor in the next frame.
func (w *Workspace) FocusEditor() { w.focusEditor = true }

// MakeError marks line, from 1, and shows msg under it.
func (w *Workspace) MakeError(line int, msg string) {
	w.errLine, w.errMsg, w.errVer = line, msg, w.Editor.Buffer.Version()
}

// ClearError removes the marks.
func (w *Workspace) ClearError() {
	w.errLine, w.errMsg = 0, ""
	w.Editor.LineBackgrounds, w.Editor.GutterMarks = nil, nil
	w.Editor.SetDiagnostics(w.Editor.Buffer.Version(), nil)
	w.Editor.SetBlocks(nil)
}

// errorLine returns the error's line from 0, or -1.
func (w *Workspace) errorLine() int {
	line := w.errLine - 1
	if w.errMsg == "" || line < 0 || line >= w.Editor.Buffer.LineCount() {
		return -1
	}
	return line
}

// markError highlights the error line, dropping it once the code changes.
func (w *Workspace) markError(t *ui.Theme) {
	buf, v := w.Editor.Buffer, w.Editor.Buffer.Version()
	if w.errLine != 0 && v != w.errVer {
		w.ClearError()
		return
	}
	if line := w.errorLine(); line >= 0 {
		start := buf.Offset(editor.Pos{Line: line})
		w.Editor.LineBackgrounds = []editor.LineBackground{{First: line, Last: line, Color: t.Danger.Alpha(0.12)}}
		w.Editor.GutterMarks = []editor.GutterMark{{Line: line, Color: t.Danger}}
		w.Editor.SetDiagnostics(v, []editor.Diagnostic{{
			Start: start, End: start + len(buf.Line(line)), Severity: editor.SeverityError, Message: w.errMsg,
		}})
		w.Editor.SetBlocks([]editor.Block{errorBlock(line, w.errMsg)})
	} else {
		w.Editor.SetBlocks(nil)
	}
}

// errorBlock shows the message under its line, moving with the text.
func errorBlock(line int, msg string) editor.Block {
	return editor.Block{Line: line, Height: 24, Label: msg, Content: func(c *ui.Context, e ui.Element, _ editor.Block) {
		t := c.Theme()
		e.Padding(t.Space(0.5), 0).Children(func() {
			ui.Row(c).Gap(t.Space(1)).Padding(t.Space(0.5), t.Space(1.5)).Radius(t.Space(0.75)).
				Background(t.Danger).Shadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, 0.2)).Children(func() {
				white := ui.RGB(255, 255, 255)
				ui.Icon(c, icon.Must("circle-alert")).Size(12, 12).TextColor(white)
				ui.Text(c, msg).FontSize(11).TextColor(white).SingleLine()
			})
		})
	}}
}

// View renders the workspace.
func (w *Workspace) View(c *ui.Context) {
	if c.Shortcut(ui.Ctrl, ui.KeyH) {
		w.openHelp()
		c.Invalidate()
	}
	if c.Shortcut(ui.Ctrl, ui.KeyR) {
		w.cfg.OnRun(c)
	}

	if pref.Practice != w.practice {
		w.practice = pref.Practice
		if w.cfg.OnPractice != nil {
			level := -1
			if w.practice {
				level = 0
			}
			w.cfg.OnPractice(level)
		}
	}

	w.help.View(c)
	settingsView(c, &w.settingsOpen)
	w.markError(c.Theme())

	ui.Row(c.Key("main")).Fill().Children(func() {
		w.cfg.Canvas(c)
		ui.Column(c).Fill().Children(func() {
			ui.Row(c).Fill().Height(36).Children(func() {
				ui.Spacer(c)
				w.copyBtn.View(c)
				IconButton(c, IconButtonOption{Icon: icon.Must("settings"), OnClick: func() { w.settingsOpen = true }})
			})
			ui.Box(c.Key("code")).Fill().Children(func() {
				elem := editor.View(c, w.Editor).Fill()
				if w.focusEditor {
					elem.Focus()
					w.focusEditor = false
				}
			})
		})
	})

	FloatButtons(c, w.helpImg, w.runImg, w.openHelp, func() { w.cfg.OnRun(c) })
}
