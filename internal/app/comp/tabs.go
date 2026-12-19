package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/internal/app/sound"
)

// AnimatedTabs renders tabs with a sliding underline indicator.
func AnimatedTabs(activeTab *ui.Signal[int], labels ...string) {
	parts := ui.TabsBase(activeTab)
	parts.List.Style(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(4), s.NoShrink(true))
	items := make([]ui.Element, len(labels))
	parts.List.Children(func() {
		for i, label := range labels {
			items[i] = parts.Tab().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(8, 12), s.Radius(6), s.NoShrink(true),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.TextColor(s.Palette.Text)),
				s.Checked(s.TextColor(s.Palette.Text), s.FontWeight(s.Semibold)),
			).Label(label).Children(func() { ui.Text(label) })
		}
	})
	ind := newTabIndicator(parts.List, items, activeTab)
	parts.List.Draw(func(p *ui.Painter, r ui.Rect) {
		rect, ok := ind.rect(r)
		if !ok {
			return
		}
		p.Fill(ui.Rect{X: rect.X + 6, Y: rect.Y + rect.H - 2, W: max(rect.W-12, 0), H: 2}, s.Palette.Accent, 1)
	})
}

type tabIndicator struct {
	list     ui.Element
	items    []ui.Element
	selected func() int
	x, w     *ui.Animated
	settled  bool
	inited   bool
	lastSel  int
	lastBox  ui.Rect
}

func newTabIndicator(list ui.Element, items []ui.Element, activeTab *ui.Signal[int]) *tabIndicator {
	ti := &tabIndicator{list: list, items: items, selected: activeTab.Peek, x: ui.NewAnimated(0, ui.Smooth), w: ui.NewAnimated(0, ui.Smooth), lastSel: -1}
	WatchChange(activeTab.Get, func(_, _ int) { sound.Play(sound.Select) })
	ui.Watch(activeTab.Get, func(to, from int) {
		toBox, okTo := ti.itemBox(to)
		if !ti.inited {
			if fromBox, okFrom := ti.itemBox(from); okFrom {
				ti.jump(fromBox)
				ti.inited = true
			}
		}
		if okTo {
			if !ti.inited {
				ti.jump(toBox)
				ti.inited = true
			} else {
				ti.x.Set(toBox.X)
				ti.w.Set(toBox.W)
			}
			ti.lastSel = to
			ti.lastBox = toBox
		}
	})
	ui.Effect(func() {
		_ = ti.x.Get()
		_ = ti.w.Get()
		ti.settled = ti.x.Settled() && ti.w.Settled()
		_ = activeTab.Get()
		ti.list.Repaint()
	})
	return ti
}

func (ti *tabIndicator) itemBox(idx int) (ui.Rect, bool) {
	if idx < 0 || idx >= len(ti.items) || !ti.items[idx].Valid() {
		return ui.Rect{}, false
	}
	b := ti.items[idx].LayoutBounds()
	cb := ti.list.LayoutBounds()
	if b.W <= 0 || b.H <= 0 || cb.W <= 0 || cb.H <= 0 {
		return ui.Rect{}, false
	}
	return ui.Rect{X: b.X - cb.X, Y: b.Y - cb.Y, W: b.W, H: b.H}, true
}

func (ti *tabIndicator) jump(r ui.Rect) { ti.x.Jump(r.X); ti.w.Jump(r.W) }

func (ti *tabIndicator) rect(listRect ui.Rect) (ui.Rect, bool) {
	sel := ti.selected()
	box, ok := ti.itemBox(sel)
	if !ok {
		return ui.Rect{}, false
	}
	if !ti.inited {
		// shortcut: first frame jumps during paint; move to a layout callback when MyGo adds one.
		ti.jump(box)
		ti.inited = true
		ti.lastSel = sel
		ti.lastBox = box
	}
	if ti.settled && sel == ti.lastSel && (box.X != ti.lastBox.X || box.W != ti.lastBox.W) {
		ti.jump(box)
		ti.lastBox = box
		return ui.Rect{X: listRect.X + box.X, Y: listRect.Y + box.Y, W: box.W, H: box.H}, true
	}
	if ti.settled {
		return ui.Rect{X: listRect.X + box.X, Y: listRect.Y + box.Y, W: box.W, H: box.H}, true
	}
	return ui.Rect{X: listRect.X + ti.x.Peek(), Y: listRect.Y + box.Y, W: ti.w.Peek(), H: box.H}, true
}
