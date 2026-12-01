package ndor

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHintSolution(t *testing.T) {
	a := New(os.DirFS("../.."))
	a.level = &Level{Hint: LevelText{En: "Use a circle"}, Solution: "circle 0, 0, 1\nfill\n"}
	a.hint.Open()

	tt := ui.NewTester(func(c *ui.Context) { a.hintView(c) }, 500, 200)
	if !tt.HasText("Use a circle") {
		t.Fatal("hint text missing")
	}

	a.useSolution(nil)
	if got := a.ws.Editor.Buffer.String(); got != a.level.Solution {
		t.Fatalf("editor = %q, want the solution", got)
	}
}
