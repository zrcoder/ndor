package comp

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestWorkspaceErrorClearsOnEdit(t *testing.T) {
	w := NewWorkspace(WorkspaceConfig{
		Code:   "circle 1\ncircle 2\n",
		Canvas: func() {},
	})
	tt := ui.NewTester(func() { w.View() }, 600, 400)
	tt.Frame()
	if tt.HasText("boom") {
		t.Fatal("error shows before it is made")
	}

	w.MakeError(2, "boom")
	tt.Frame()
	if !tt.HasText("boom") {
		t.Fatal("error block does not show")
	}
	if len(w.Editor.GutterMarks) == 0 || len(w.Editor.LineBackgrounds) == 0 {
		t.Fatal("error marks do not show")
	}
	if len(w.Editor.Diagnostics()) != 0 {
		t.Fatal("error shows a squiggle and hover card")
	}
	if m := w.Editor.GutterMarks; len(m) != 1 || m[0].Icon != editor.GutterError || m[0].Tooltip != "boom" {
		t.Fatalf("gutter mark: %+v", m)
	}
	if b := w.Editor.Blocks(); len(b) != 1 || b[0].Key != "boom" {
		t.Fatalf("error block: %+v", b)
	}

	if err := tt.Focus("Code"); err != nil {
		t.Fatal(err)
	}
	tt.Type("x")
	if w.errLine != 0 || w.errMsg != "" {
		t.Fatal("error survives typing")
	}
	if len(w.Editor.GutterMarks) != 0 || len(w.Editor.LineBackgrounds) != 0 {
		t.Fatal("error gutter survives typing")
	}
	if len(w.Editor.Blocks()) != 0 {
		t.Fatal("error block survives typing")
	}
	if tt.HasText("boom") {
		t.Fatal("error block survives typing")
	}

	w.MakeError(2, "boom")
	tt.Frame()
	if !tt.HasText("boom") {
		t.Fatal("error block does not show again")
	}
	tt.Key(0, ui.KeyBackspace)
	if w.errLine != 0 || w.errMsg != "" || len(w.Editor.GutterMarks) != 0 {
		t.Fatal("error marks survive deleting")
	}
	if len(w.Editor.Blocks()) != 0 {
		t.Fatal("error block survives deleting")
	}
	if tt.HasText("boom") {
		t.Fatal("error block survives deleting")
	}

	w.MakeError(2, "boom")
	tt.Frame()
	w.MakeError(2, "bang")
	tt.Frame()
	if !tt.HasText("bang") || tt.HasText("boom") {
		t.Fatal("new message keeps the old error block")
	}
}

func TestRunButtonKeepsEditorFocus(t *testing.T) {
	var w *Workspace
	w = NewWorkspace(WorkspaceConfig{
		Code:   "circle 1\ncircle 2\n",
		Canvas: func() {},
		OnRun:  func() { w.MakeError(2, "boom") },
	})
	tt := ui.NewTester(func() { w.View() }, 600, 400)
	tt.Frame()
	if err := tt.Focus("Code"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("boom") {
		t.Fatal("error block does not show after run")
	}
	if !tt.Focused("Code") {
		t.Fatal("run button takes focus from the editor")
	}
}

func TestErrorKeepsCaretBlinking(t *testing.T) {
	var w *Workspace
	w = NewWorkspace(WorkspaceConfig{
		Code:   "circle 1\ncircle 2\n",
		Canvas: func() {},
		OnRun:  func() { w.MakeError(2, "boom") },
	})
	tt := ui.NewTester(func() { w.View() }, 600, 400)
	tt.Frame()
	if err := tt.Focus("Code"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Run"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("boom") || !tt.Focused("Code") {
		t.Fatal("error block or editor focus missing after run")
	}
	// Remaking the editor on Bump stops its blink with the caret frozen in
	// its current phase, which is invisible half the time.
	prev := append([]byte(nil), tt.Image().Pix...)
	toggles := 0
	for range 24 {
		tt.Advance(100 * time.Millisecond)
		if cur := tt.Image().Pix; !bytes.Equal(prev, cur) {
			toggles++
			prev = append(prev[:0], cur...)
		}
	}
	if toggles < 2 {
		t.Fatalf("caret stopped blinking after the error showed (%d toggles in 2.4s)", toggles)
	}
}
