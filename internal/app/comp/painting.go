package comp

import (
	"time"

	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaintingDuration is how long the painting overlay shows.
const PaintingDuration = 600 * time.Millisecond

// PaintingActive reports whether the painting overlay shows until.
func PaintingActive(until time.Time) bool {
	return !ui.Current().Preferences().ReduceMotion && ui.Current().Now().Before(until)
}

// Painting draws the painting overlay across the window.
func Painting(left, right *ui.Bitmap) {
	ui.Row().Key("painting").Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0),
		s.Align(s.Center), s.Justify(s.Center)).PassThrough(true).Children(func() {
		ui.Row().Style(s.Radius(10), s.Background(s.RGBA(255, 255, 255, 0.6)),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 30, Color: s.RGBA(0, 0, 0, 0.3)})).Label("Painting").Children(func() {
			if left != nil {
				ui.Image(left).Style(s.MaxHeight(s.Percent(31)))
			}

			loading.Blocks(loading.Options{
				Size:  80,
				Color: s.Palette.Accent,
			})

			if right != nil {
				ui.Image(right).Style(s.MaxHeight(s.Percent(28)))
			}
		})
	})
}
