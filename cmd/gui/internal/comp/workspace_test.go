package comp

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWorkspaceErrorBlock(t *testing.T) {
	w := NewWorkspace(os.DirFS("../.."), WorkspaceConfig{
		Code:   "circle 1\ncircle 2\n",
		Canvas: func(*ui.Context) {},
	})
	tt := ui.NewTester(func(c *ui.Context) { w.View(c) }, 600, 400)
	tt.Frame()
	if tt.HasText("boom") {
		t.Fatal("error shows before it is made")
	}

	w.MakeError(2, "boom")
	tt.Frame()
	if !tt.HasText("boom") {
		t.Fatal("error block does not show")
	}

	w.Editor.Buffer.Set("circle 1\n")
	tt.Frame()
	if tt.HasText("boom") {
		t.Fatal("error block survives an edit")
	}
}
