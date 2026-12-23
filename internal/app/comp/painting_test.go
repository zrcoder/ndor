package comp

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPaintingDrawsCentered(t *testing.T) {
	tt := ui.NewTester(func() {
		Painting(nil, nil)
	}, 200, 200)
	tt.Frame()

	r, ok := tt.Find("Painting")
	if !ok {
		t.Fatal("painting does not show")
	}
	if cx, cy := r.X+r.W/2, r.Y+r.H/2; cx != 100 || cy != 100 {
		t.Fatalf("painting is not centered in the window: center (%v, %v)", cx, cy)
	}
}

func TestPaintingActive(t *testing.T) {
	expired := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		ui.Show(func() bool {
			until := ui.Current().Now().Add(time.Hour)
			if expired.Get() {
				until = ui.Current().Now().Add(-time.Hour)
			}
			return PaintingActive(until)
		}, func() {
			ui.Text("active")
		})
		ui.Button("expire").OnClick(func() { expired.Set(true) })
		ui.Button("extend").OnClick(func() { expired.Set(false) })
	}, 200, 100)

	tt.Frame()
	if !tt.HasText("active") {
		t.Fatal("painting not active before its deadline")
	}

	if err := tt.Click("expire"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("active") {
		t.Fatal("painting is still active after its deadline")
	}

	if err := tt.Click("extend"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("active") {
		t.Fatal("painting did not return after a new run")
	}
}
