package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/locales"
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

const (
	imageButtonWidth  = float32(64)
	imageButtonHeight = float32(72)
)

// FloatButtons renders the help and run buttons in the bottom corners.
func FloatButtons(helpImg, runImg *ui.Bitmap, onHelp, onRun, onSettings func()) {
	m := locales.In(ui.Current().Locale())
	ui.Row().Key("help-float").Style(s.Bottom(0), s.Left(10), s.Position(s.Absolute), s.Align(s.End), s.Gap(4)).Children(func() {
		ImageButton(helpImg, m.Help(), onHelp)
		ui.ButtonBase().Style(s.Padding(6)).
			OnClick(func() {
				sound.Play(sound.Tap)
				if onSettings != nil {
					onSettings()
				}
			}).
			Children(func() {
				ui.Icon(assets.Icon("settings")).Style(s.Width(22), s.Height(22), s.TextColor(s.RGB(0, 0, 0)), s.Origin(0.5, 1), s.Hover(s.Scale(1.2)))
			})
	})
	ui.Column().Key("run-float").Style(s.Bottom(0), s.Right(10), s.Position(s.Absolute)).Children(func() {
		// Keep the caret: error marks must not hide it.
		ImageButton(runImg, m.Run(), onRun).KeepFocus()
	})
}

// ImageButton renders an image button sized for the floating corners. The
// image eases larger while the pointer is over the button.
func ImageButton(img *ui.Bitmap, label string, onClick func()) ui.Element {
	w := imageButtonWidth - 21
	h := w * 506 / 529 // match image aspect so it doesn't letterbox
	btn := ui.ButtonBase().Style(s.Width(w), s.Height(h), s.Origin(0.5, 1), s.Hover(s.Scale(1.2)))
	btn.OnClick(func() {
		if onClick == nil {
			return
		}
		sound.Play(sound.Tap)
		onClick()
	})
	btn.Children(func() {
		if img == nil {
			return
		}
		ui.Image(img).Style(s.Width(w), s.Height(h))
		if label != "" {
			ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Direction(s.Vertical), s.Justify(s.End), s.Align(s.Center), s.Opacity(0), s.Hover(s.Opacity(1))).Children(func() {
				ui.Text(label).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.RGB(0, 0, 0)))
			})
		}
	})
	return btn
}
