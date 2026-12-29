package comp

import (
	"os"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/locales"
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
			panel.Style(sketchAttrs(s.Radius(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				s.Padding(12), s.Gap(8), s.MaxWidth(420))...)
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

// SaveSVG writes data to a user-chosen SVG file and reports the result.
func SaveSVG(defaultName string, data []byte, notice *Notice) {
	if data == nil {
		return
	}
	m := locales.In(mygo.App.Locale())
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       m.SaveImage(),
			DefaultPath: defaultName,
			Filters:     []mygo.FileFilter{{Name: m.SvgImage(), Extensions: []string{"svg"}}},
		})
		if err != nil {
			notifySave(notice, err)
			return
		}
		if path == "" {
			return
		}
		notifySave(notice, os.WriteFile(path, data, 0o644))
	}()
}

func notifySave(notice *Notice, err error) {
	mygo.RunOnMain(func() {
		m := locales.In(mygo.App.Locale())
		if err != nil {
			notice.Show(ToneDanger, m.SaveFailed(), err.Error(), 3*time.Second)
		} else {
			notice.Show(ToneSuccess, m.Saved(), "", 2*time.Second)
		}
	})
}
