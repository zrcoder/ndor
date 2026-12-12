package turtle

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
)

func TestResultViewCloseAndNext(t *testing.T) {
	a := &App{index: Index{Levels: []string{"101", "102"}}}
	a.result.show(comp.ToneSuccess, "Passed!", 3)

	tt := ui.NewTester(func() { a.resultView() }, 500, 200)
	if !tt.HasText("Passed!") || !tt.HasText("Next level") || tt.HasText("Close") {
		t.Fatal("result alert should show its message and next button, without a close button")
	}
	tt.ClickAt(ui.Point{X: 5, Y: 5})
	if a.result.IsOpen() {
		t.Fatal("result stayed open after outside click")
	}
}

func TestResultNoNextOnFailure(t *testing.T) {
	for _, tone := range []comp.Tone{comp.ToneDanger, comp.ToneWarning} {
		a := &App{index: Index{Levels: []string{"101", "102"}}}
		a.result.show(tone, "Failed!", 0)
		tt := ui.NewTester(func() { a.resultView() }, 500, 200)
		if !tt.HasText("Failed!") || tt.HasText("Next level") {
			t.Fatal("failed result should not offer the next-level button")
		}
	}
}

func TestResultDismissOutsideAndEsc(t *testing.T) {
	a := &App{index: Index{Levels: []string{"101"}}}
	a.result.show(comp.ToneSuccess, "Passed!", 3)
	tt := ui.NewTester(func() { a.resultView() }, 500, 200)

	tt.ClickAt(ui.Point{X: 5, Y: 5})
	if a.result.IsOpen() {
		t.Fatal("outside click did not close the result")
	}

	a.result.show(comp.ToneSuccess, "Passed!", 3)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.result.IsOpen() {
		t.Fatal("Escape did not close the result")
	}
}
