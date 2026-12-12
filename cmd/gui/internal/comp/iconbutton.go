package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
)

// IconButtonOption configures an IconButton.
type IconButtonOption struct {
	Icon       *ui.SVG
	SecondIcon *ui.SVG
	ShowSecond bool
	Label      string
	OnClick    func()
	Primary    bool
}

// IconButton renders a small icon button.
func IconButton(opt IconButtonOption) ui.Element {
	btn := ui.ButtonBase().Style(s.Margin(8), s.Padding(6), s.Radius(6))
	if opt.Label != "" {
		btn = btn.Label(opt.Label)
	}
	if opt.Primary {
		btn = btn.Style(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	} else {
		btn = btn.Style(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover)))
	}
	showIcon := opt.Icon
	if opt.SecondIcon != nil && opt.ShowSecond {
		showIcon = opt.SecondIcon
	}
	btn.Children(func() {
		ui.Icon(showIcon).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text))
	})
	btn.OnClick(func() {
		sound.Play(sound.Tap)
		if opt.OnClick != nil {
			opt.OnClick()
		}
	})
	return btn
}
