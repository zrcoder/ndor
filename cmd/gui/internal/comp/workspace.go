package comp

import (
	"io/fs"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/zrcoder/ndor/cmd/gui/internal/assets"
	"github.com/zrcoder/ndor/cmd/gui/internal/icon"
)

// WorkspaceConfig configures the shared workspace shell.
type WorkspaceConfig struct {
	Code       string
	DocModule  string
	Canvas     func()
	OnRun      func()
	OnPractice func(level int) // fired on tutorial toggle: 0 to enter, -1 to leave
	OnHelp     func()          // replaces opening the docs, e.g. with a level hint
}

// Workspace lays out the canvas, code editor, help dialog and floating buttons.
type Workspace struct {
	Rev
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
	settingsOpen *ui.Signal[bool]
	practice     bool
}

// NewWorkspace creates a workspace.
func NewWorkspace(fsys fs.FS, cfg WorkspaceConfig) *Workspace {
	w := &Workspace{
		cfg:          cfg,
		helpImg:      assets.Bitmap(fsys, "teacher_labeled.png"),
		runImg:       assets.Bitmap(fsys, "gopher_labeled.png"),
		settingsOpen: ui.NewSignal(false),
	}
	practice.Set(pref.Practice)
	w.Editor = &editor.State{
		Buffer:       editor.NewBuffer(cfg.Code),
		Indent:       editor.IndentDetect,
		GutterDigits: 2,
		Label:        "Code",
	}
	w.Editor.Buffer.SetLanguage(editor.LanguageNamed("c"))

	title := cfg.DocModule
	if title != "" {
		title = strings.ToUpper(title[:1]) + title[1:]
	}
	w.help = NewHelp(HelpConfig{
		Title:   title,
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
	w.Bump()
}

// ClearError removes the marks.
func (w *Workspace) ClearError() {
	w.clearError()
	w.Bump()
}

// clearError removes the marks without asking for a frame, for the render
// that sees the code change.
func (w *Workspace) clearError() {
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
		w.clearError()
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
	return editor.Block{Line: line, Height: 24, Label: msg,
		Content: func(e ui.Element, _ editor.Block) {
			e.Style(s.Padding(2, 0)).Children(func() {
				ui.Row().Style(s.Gap(4), s.Padding(2, 6), s.Radius(3),
					s.Background(s.Palette.Danger), s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: s.RGBA(0, 0, 0, 0.2)})).Children(func() {
					white := s.RGB(255, 255, 255)
					ui.Icon(icon.Must("circle-alert")).Style(s.Width(12), s.Height(12), s.TextColor(white))
					ui.Text(msg).Style(s.FontSize(11), s.TextColor(white), s.SingleLine(true))
				})
			})
		}}
}

// View renders the workspace.
func (w *Workspace) View() {
	w.Live(func() {
		ui.Shortcut(ui.Ctrl, ui.KeyH, func() { w.openHelp() })
		ui.Shortcut(ui.Ctrl, ui.KeyR, func() {
			if w.cfg.OnRun != nil {
				w.cfg.OnRun()
			}
		})

		w.help.View()
		settingsView(w.settingsOpen)
		w.markError(ui.Current().Theme())

		// shortcut: an edit alone does not run the view again, so the error
		// block goes on the next run; upgrade with a buffer edit hook.
		if on := practice.Get(); on != w.practice {
			w.practice = on
			level := -1
			if on {
				level = 0
			}
			ui.Current().Post(func() {
				if w.cfg.OnPractice != nil {
					w.cfg.OnPractice(level)
				}
			})
		}

		ui.Row().Key("main").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			w.cfg.Canvas()
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(36)).Children(func() {
					ui.Spacer()
					w.copyBtn.View()
					IconButton(IconButtonOption{Icon: icon.Must("settings"), OnClick: func() {
						syncSettings()
						w.settingsOpen.Set(true)
					}})
				})
				ui.Box().Key("code").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					elem := editor.View(w.Editor).Style(s.Width(s.Fill), s.Height(s.Fill))
					if w.focusEditor {
						elem.Focus()
						w.focusEditor = false
					}
				})
			})
		})

		FloatButtons(w.helpImg, w.runImg, w.openHelp, func() {
			if w.cfg.OnRun != nil {
				w.cfg.OnRun()
			}
		})
	})
}
