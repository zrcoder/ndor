package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
)

const (
	imageButtonWidth  = float32(64)
	imageButtonHeight = float32(72)
)

// ImageButton renders an image button sized for the floating corners. The
// image eases larger while the pointer is over the button.
func ImageButton(img *ui.Bitmap, onClick func()) ui.Element {
	btn := ui.ButtonBase().Style(s.Width(imageButtonWidth), s.Height(imageButtonHeight))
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
		ui.Image(img).Style(
			s.Width(imageButtonWidth-21), s.Height(imageButtonHeight-12),
			s.Hover(s.Scale(1.2)),
		)
	})
	return btn
}

// FloatButtons renders the help and run buttons in the bottom corners.
func FloatButtons(helpImg, runImg *ui.Bitmap, onHelp, onRun func()) {
	ui.Column().Key("help-float").Style(s.Width(imageButtonWidth), s.Height(imageButtonHeight),
		s.Bottom(0), s.Left(4), s.Position(s.Absolute)).Children(func() {
		ImageButton(helpImg, onHelp)
	})
	ui.Column().Key("run-float").Style(s.Width(imageButtonWidth), s.Height(imageButtonHeight),
		s.Bottom(0), s.Right(0), s.Position(s.Absolute)).Children(func() {
		ImageButton(runImg, onRun)
	})
}
