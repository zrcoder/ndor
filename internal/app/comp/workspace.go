package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/sound"
	"github.com/zrcoder/ndor/internal/font"
)

// WorkspaceConfig configures the shared workspace shell.
type WorkspaceConfig struct {
	Code        string
	DocModule   string
	Canvas      func()
	OnRun       func()
	OnPractice  func(level int) // fired on tutorial toggle: 0 to enter, -1 to leave
	OnHelp      func()          // replaces opening the docs, e.g. with a level hint
	Completions []editor.Completion
}

// Workspace lays out the canvas, code editor, help dialog and floating buttons.
type Workspace struct {
	Rev
	Editor      *editor.State
	cfg         WorkspaceConfig
	help        *Help
	copy        *CopyState
	helpImg     *ui.Bitmap
	runImg      *ui.Bitmap
	errLine     int
	errMsg      string
	focusEditor bool
	practice    bool
	editorEl    ui.Element
}

// NewWorkspace creates a workspace.
func NewWorkspace(cfg WorkspaceConfig) *Workspace {
	w := &Workspace{
		cfg:     cfg,
		helpImg: assets.Bitmap("teacher.png"),
		runImg:  assets.Bitmap("gopher.png"),
	}
	w.Editor = &editor.State{
		Buffer:        editor.NewBuffer(cfg.Code),
		Indent:        editor.IndentDetect,
		GutterDigits:  2,
		Label:         "Code",
		SmoothCaret:   true,
		BracketColors: true,
	}
	w.Editor.Buffer.SetLanguage(xgoLanguage(cfg.Completions))
	w.Editor.Buffer.OnEdit(func(editor.Snapshot, editor.Snapshot, []editor.Change) {
		if w.errLine != 0 || w.errMsg != "" {
			w.ClearError()
		}
	})
	if len(cfg.Completions) > 0 {
		items := cfg.Completions
		w.Editor.OnCompletion = func(r editor.CompletionRequest) {
			w.Editor.ShowCompletions(r.Offset-len(r.Prefix), items)
		}
	}

	w.help = NewHelp(HelpConfig{
		Module: cfg.DocModule,
	})
	w.copy = NewCopyState()
	return w
}

// ClearError removes the marks.
func (w *Workspace) ClearError() {
	w.clearError()
	w.Bump()
}

// Docs opens the help document modal.
func (w *Workspace) Docs() { w.help.Open() }

func (w *Workspace) FocusEditor() {
	w.focusEditor = true
	w.Bump()
}

// MakeError marks line, from 1, and shows msg under it.
func (w *Workspace) MakeError(line int, msg string) {
	w.errLine, w.errMsg = line, msg
	w.Bump()
}

// View renders the workspace.
func (w *Workspace) View() {
	ui.DynamicOn(shortcutRev.Get, func(int) {
		for _, b := range keyBindings {
			k := shortcutOf(b.id)
			if k.IsZero() {
				continue
			}
			ui.Shortcut(k.Mods, k.Key, func() {
				if settingsRecording.Get() {
					return
				}
				switch b.id {
				case "settings":
					sound.Play(sound.Tap)
					OpenSettings()
				case "run":
					w.run()
				case "help":
					w.openHelp()
				}
			})
		}
	})

	w.help.View()

	ui.Row().Key("main").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		w.Live(func() { w.cfg.Canvas() })
		ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(36)).Children(func() {
				ui.Spacer()
				CopyButton("Copy", false, w.copy, func() string { return w.Editor.Buffer.String() })
			})
			// Kept mounted: remaking the editor freezes its caret blink.
			if SketchOn.Peek() {
				w.Editor.Font.Family = font.Sketch()
			} else {
				w.Editor.Font.Family = ""
			}
			ui.Box().Key("code").Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				w.editorEl = editor.View(w.Editor).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	})

	w.Live(func() { FloatButtons(w.helpImg, w.runImg, w.openHelp, w.run, OpenSettings) })

	w.Effect(func() {
		w.markError(ui.Current().Theme())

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

		if w.focusEditor {
			w.focusEditor = false
			w.editorEl.Focus()
		}
	})
}

// clearError removes the marks without asking for a frame.
func (w *Workspace) clearError() {
	w.errLine, w.errMsg = 0, ""
	w.Editor.LineBackgrounds, w.Editor.GutterMarks = nil, nil
	w.Editor.SetBlocks(nil)
	w.Editor.Refresh()
}

func (w *Workspace) run() {
	if w.cfg.OnRun != nil {
		w.cfg.OnRun()
	}
}

// openHelp runs the help button action: the app's own when it has one.
func (w *Workspace) openHelp() {
	if w.cfg.OnHelp != nil {
		w.cfg.OnHelp()
		return
	}
	w.help.Open()
}

// No diagnostics: their squiggle and hover repeat the error block below.
func (w *Workspace) markError(t *ui.Theme) {
	if line := w.errorLine(); line >= 0 {
		w.Editor.LineBackgrounds = []editor.LineBackground{{First: line, Last: line, Color: t.Danger.Alpha(0.12)}}
		w.Editor.GutterMarks = []editor.GutterMark{{
			Line: line, Color: t.Danger, Icon: editor.GutterError, Tooltip: w.errMsg,
		}}
		w.Editor.SetBlocks([]editor.Block{errorBlock(line, w.errMsg)})
	} else if w.errMsg != "" {
		w.Editor.LineBackgrounds, w.Editor.GutterMarks = nil, nil
		w.Editor.SetBlocks([]editor.Block{errorBlock(0, w.errMsg)})
	} else {
		w.Editor.SetBlocks(nil)
	}
	w.Editor.Refresh()
}

// errorLine returns the error's line from 0, or -1.
func (w *Workspace) errorLine() int {
	line := w.errLine - 1
	if w.errMsg == "" || line < 0 || line >= w.Editor.Buffer.LineCount() {
		return -1
	}
	return line
}

// errorBlock shows the message under its line, moving with the text.
func errorBlock(line int, msg string) editor.Block {
	// Keyed by message so SetBlocks reuses the element while unchanged.
	return editor.Block{Line: line, Height: 24, Label: msg, Key: msg,
		Content: func(e ui.Element, _ editor.Block) {
			e.Style(s.Padding(2, 0)).Children(func() {
				ui.Row().Style(s.Gap(4), s.Padding(2, 6), s.Radius(3),
					s.Background(s.Palette.Danger), s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: s.RGBA(0, 0, 0, 0.2)})).Children(func() {
					white := s.RGB(255, 255, 255)
					ui.Icon(assets.Icon("circle-alert")).Style(s.Width(12), s.Height(12), s.TextColor(white))
					ui.Text(msg).Style(s.FontSize(11), s.TextColor(white), s.SingleLine(true))
				})
			})
		}}
}
