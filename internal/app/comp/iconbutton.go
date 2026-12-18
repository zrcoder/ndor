package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/sound"
)

// IconButtonOption configures an IconButton.
type IconButtonOption struct {
	Icon       *ui.SVG
	SecondIcon *ui.SVG
	ShowSecond func() bool
	Label      string
	OnClick    func()
	Primary    bool
	Ghost      bool
}

// IconButton renders a small icon button.
func IconButton(opt IconButtonOption) ui.Element {
	btn := ui.ButtonBase().Style(s.Margin(8), s.Padding(6), s.Radius(6))
	if opt.Label != "" {
		btn = btn.Label(opt.Label)
	}
	iconColor := s.Palette.Text
	switch {
	case opt.Primary:
		btn = btn.Style(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
		iconColor = s.Palette.AccentText
	case opt.Ghost:
		btn = btn.Style(s.Background(s.Transparent), s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover)))
		iconColor = s.Palette.TextMuted
	default:
		btn = btn.Style(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover)))
	}
	btn.Children(func() {
		if opt.SecondIcon != nil && opt.ShowSecond != nil {
			ui.Show(opt.ShowSecond, func() {
				ui.Icon(opt.SecondIcon).Style(s.Width(16), s.Height(16), s.TextColor(iconColor))
			}, func() {
				ui.Icon(opt.Icon).Style(s.Width(16), s.Height(16), s.TextColor(iconColor))
			})
			return
		}
		ui.Icon(opt.Icon).Style(s.Width(16), s.Height(16), s.TextColor(iconColor))
	})
	btn.OnClick(func() {
		sound.Play(sound.Tap)
		if opt.OnClick != nil {
			opt.OnClick()
		}
	})
	return btn
}
