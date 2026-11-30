package comp

import (
	"testing"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/egoist/mygo/ui"
)

func TestAlertDismiss(t *testing.T) {
	var a Alert
	a.Open()
	tt := ui.NewTester(func(c *ui.Context) {
		a.View(c, feedback.ToneInfo, "Hint", "Use a loop", nil)
	}, 400, 300)
	if !a.IsOpen() || !tt.HasText("Hint") || !tt.HasText("Use a loop") {
		t.Fatal("alert does not show its message")
	}

	tt.ClickAt(5, 5)
	if a.IsOpen() {
		t.Fatal("outside click did not close the alert")
	}

	a.Open()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.IsOpen() {
		t.Fatal("Escape did not close the alert")
	}
}

func TestAlertContentClose(t *testing.T) {
	var a Alert
	a.Open()
	tt := ui.NewTester(func(c *ui.Context) {
		a.View(c, feedback.ToneInfo, "Hint", "Use a loop", func(close func()) {
			ui.ButtonBase(c).Label("Done").Padding(8).Radius(4).OnClick(close)
		})
	}, 400, 300)
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	if a.IsOpen() {
		t.Fatal("content close did not dismiss the alert")
	}
}
