package star

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/egoist/mygo/ui"
)

func TestResultViewCloseAndNext(t *testing.T) {
	a := &App{index: Index{Levels: []string{"101", "102"}}}
	a.result.show(feedback.ToneSuccess, "Passed!", "3/3 stars", 3)

	tt := ui.NewTester(func(c *ui.Context) { a.resultView(c) }, 500, 200)
	if !tt.HasText("Passed!") || !tt.HasText("Next level") || tt.HasText("Close") {
		t.Fatal("result alert should show its message and next button, without a close button")
	}
	tt.ClickAt(5, 5)
	if a.result.IsOpen() {
		t.Fatal("result stayed open after outside click")
	}
}

func TestResultNoNextOnFailure(t *testing.T) {
	for _, tone := range []feedback.Tone{feedback.ToneDanger, feedback.ToneWarning} {
		a := &App{index: Index{Levels: []string{"101", "102"}}}
		a.result.show(tone, "Failed!", "", 0)
		tt := ui.NewTester(func(c *ui.Context) { a.resultView(c) }, 500, 200)
		if !tt.HasText("Failed!") || tt.HasText("Next level") {
			t.Fatal("failed result should not offer the next-level button")
		}
	}
}

func TestResultDismissOutsideAndEsc(t *testing.T) {
	a := &App{index: Index{Levels: []string{"101"}}}
	a.result.show(feedback.ToneSuccess, "Passed!", "3/3 stars", 3)
	tt := ui.NewTester(func(c *ui.Context) { a.resultView(c) }, 500, 200)

	tt.ClickAt(5, 5)
	if a.result.IsOpen() {
		t.Fatal("outside click did not close the result")
	}

	a.result.show(feedback.ToneSuccess, "Passed!", "3/3 stars", 3)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.result.IsOpen() {
		t.Fatal("Escape did not close the result")
	}
}
