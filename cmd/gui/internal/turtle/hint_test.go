package turtle

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHintViewDismiss(t *testing.T) {
	a := &App{cfg: &Config{Hint: Text{En: "Use a loop"}}}
	a.hint.Open()
	tt := ui.NewTester(func() { a.hintView() }, 500, 200)
	if !tt.HasText("Hint") || !tt.HasText("Use a loop") || !tt.HasText("Solution") || tt.HasText("Close") {
		t.Fatal("hint alert should show the hint and solution button, without a close button")
	}
	tt.ClickAt(ui.Point{X: 5, Y: 5})
	if a.hint.IsOpen() {
		t.Fatal("hint alert stayed open after outside click")
	}
}
