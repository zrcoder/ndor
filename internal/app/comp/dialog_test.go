package comp

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestShowDialogWithImage(t *testing.T) {
	open := ui.NewSignal(true)
	clickedBtn := -1
	opt := DialogOption{
		Title:   "Dialog",
		Open:    open,
		Buttons: []string{"Left", "Right"},
		OnClick: func(btnIndex int) {
			clickedBtn = btnIndex
		},
	}
	tt := ui.NewTester(func() {
		ShowDialogWithImage(opt)
	}, 400, 300)
	tt.Frame()

	if !tt.HasText("Left") || !tt.HasText("Right") {
		t.Errorf("expected buttons")
	}

	if err := tt.Click("Left"); err != nil {
		t.Fatal(err)
	}
	if clickedBtn != 0 {
		t.Errorf("expected clickedBtn 0, got %d", clickedBtn)
	}
}

func TestShowDialogWithImageDismissed(t *testing.T) {
	open := ui.NewSignal(true)
	outsideClicked := false

	opt := DialogOption{
		Title:   "Dialog",
		Open:    open,
		Buttons: []string{"Button"},
		OnClick: func(btnIndex int) {
			outsideClicked = true
		},
	}
	tt := ui.NewTester(func() {
		ShowDialogWithImage(opt)
	}, 400, 300)
	tt.Frame()
	tt.ClickAt(ui.Point{X: 5, Y: 5})
	if outsideClicked {
		t.Error("outside click should not trigger before modal is dismissed")
	}
	if open.Peek() {
		t.Error("outside click should dismiss the dialog")
	}
}
