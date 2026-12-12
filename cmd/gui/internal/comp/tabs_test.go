package comp

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestAnimatedTabsSwitch(t *testing.T) {
	sel := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		AnimatedTabs(sel, "A", "B")
	}, 240, 80)

	tt.Frame()
	bottom := func(name string) color.RGBA {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("tab %s missing", name)
		}
		return tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H-1))
	}
	accent := bottom("A")
	if bottom("B") == accent {
		t.Fatal("underline already under B before click")
	}

	if err := tt.Click("B"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if got := sel.Peek(); got != 1 {
		t.Fatalf("selected tab after click = %d, want 1", got)
	}
	if bottom("B") != accent {
		t.Fatal("underline did not move to B")
	}
	if bottom("A") == accent {
		t.Fatal("underline still under A")
	}

	// Rapid switching mid-animation.
	if err := tt.Click("A"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(50 * time.Millisecond)
	if err := tt.Click("B"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if got := sel.Peek(); got != 1 {
		t.Fatalf("selected tab after rapid switch = %d, want 1", got)
	}

	tt.Resize(320, 80)
	tt.Frame()
	if got := sel.Peek(); got != 1 {
		t.Fatalf("selected tab after resize = %d, want 1", got)
	}

	if got := tt.Untracked(); len(got) != 0 {
		t.Fatalf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Fatalf("static effects: %v", got)
	}
}
