package comp

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/locales"
	"github.com/zrcoder/ndor/internal/app/sound"
)

const (
	imageButtonWidth  = float32(64)
	imageButtonHeight = float32(72)
)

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

// FloatButtons renders the help and run buttons in the bottom corners.
func FloatButtons(helpImg, runImg *ui.Bitmap, onHelp, onRun, onSettings func()) {
	m := locales.In(ui.Current().Locale())
	runLabel := "Run"
	if strings.HasPrefix(ui.Current().Locale(), "zh") {
		runLabel = "绘制"
	}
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
		// Keep the caret in the editor: the error marks shown after a run must not hide it.
		ImageButton(runImg, runLabel, onRun).KeepFocus()
	})
}
