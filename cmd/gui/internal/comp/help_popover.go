package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/cmd/gui/internal/icon"
)

// HelpPopover is a "?" button whose help shows while it is hovered or
// focused.
func HelpPopover(label, help string) ui.Element {
	b := ui.ButtonBase().Label(label).Style(s.Padding(4), s.Radius(999),
		s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
	b.Children(func() {
		ui.Icon(icon.Must("circle-question-mark")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	})
	ui.TooltipBase(b, label, func(tip ui.Element) {
		tip.Style(s.Radius(6), s.Background(s.RGB(30, 30, 30)), s.Padding(8))
		tip.Children(func() {
			ui.Text(help).Style(s.MaxWidth(260), s.TextColor(s.RGB(255, 255, 255)))
		})
	})
	return b
}
