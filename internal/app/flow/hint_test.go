package flow

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHintSolution(t *testing.T) {
	a := New(os.DirFS("../../.."))
	a.level = &Level{Hint: LevelText{En: "Use a diamond"}, Solution: `node("A").shape("diamond")` + "\n"}
	a.hint.Open()

	tt := ui.NewTester(func() { a.hintView() }, 500, 200)
	if !tt.HasText("Use a diamond") {
		t.Fatal("hint text missing")
	}

	if err := tt.Click("Solution"); err != nil {
		t.Fatal(err)
	}
	if got := a.ws.Editor.Buffer.String(); got != a.level.Solution {
		t.Fatalf("editor = %q, want the solution", got)
	}
}
