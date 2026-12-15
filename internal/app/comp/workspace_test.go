package comp

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWorkspaceErrorBlock(t *testing.T) {
	w := NewWorkspace(os.DirFS("../../.."), WorkspaceConfig{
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

	// An edit alone does not run the view again; the next frame of the
	// workspace (a run, which clears the error) drops the block.
	w.Editor.Buffer.Set("circle 1\n")
	w.Bump()
	tt.Frame()
	if tt.HasText("boom") {
		t.Fatal("error block survives an edit")
	}
}
