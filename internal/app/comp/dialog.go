package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DialogOption configures a dialog shown with ShowDialogWithImage.
type DialogOption struct {
	Title   string
	Open    *ui.Signal[bool]
	Img     *ui.Bitmap
	Buttons []string
	OnClick func(btnIndex int)
}

// ShowDialogWithImage shows an image dialog; the last button is the primary action.
func ShowDialogWithImage(opt DialogOption) {
	if opt.Open == nil {
		return
	}
	ui.Show(opt.Open.Get, func() {
		ui.Dialog(opt.Open, func(panel ui.Element) {
			panel.Style(s.Radius(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Padding(12), s.Gap(8), s.MaxWidth(420))
			panel.Children(func() {
				if opt.Title != "" {
					ui.Text(opt.Title).Style(s.FontWeight(s.Bold))
				}
				if opt.Img != nil {
					ui.Image(opt.Img).Style(s.Width(80), s.Height(100), s.Margin(0, 18))
				}
				ui.Row().Children(func() {
					for i, text := range opt.Buttons {
						btnIdx := i
						fn := func() {
							opt.Open.Set(false)
							if opt.OnClick != nil {
								opt.OnClick(btnIdx)
							}
						}
						btn := ui.Button(text).OnClick(fn)
						if btnIdx == len(opt.Buttons)-1 {
							btn = btn.Style(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
						}
						btn.Style(s.Margin(0, 10))
					}
				})
			})
		})
	})
}
