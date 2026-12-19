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

func TestTabIndicatorSettledUsesTabBox(t *testing.T) {
	sel := ui.NewSignal(0)
	var ti *tabIndicator
	var list ui.Element
	tt := ui.NewTester(func() {
		parts := ui.TabsBase(sel)
		items := make([]ui.Element, 2)
		parts.List.Children(func() {
			for i, label := range []string{"A", "B"} {
				items[i] = parts.Tab().Label(label).Children(func() { ui.Text(label) })
			}
		})
		list = parts.List
		ti = newTabIndicator(list, items, sel)
	}, 240, 80)
	tt.Frame()

	box, ok := ti.itemBox(0)
	if !ok {
		t.Fatal("no box for tab A")
	}
	lr := list.LayoutBounds()
	ti.rect(lr) // initialize lastBox like the paint callback does

	// A layout change can leave the animated values behind the tab box.
	ti.x.Jump(box.X - 10)
	ti.w.Jump(box.W - 10)
	got, ok := ti.rect(lr)
	if !ok {
		t.Fatal("rect failed")
	}
	if got.X != lr.X+box.X || got.W != box.W {
		t.Fatalf("rect = %+v, want X=%v W=%v", got, lr.X+box.X, box.W)
	}
}
