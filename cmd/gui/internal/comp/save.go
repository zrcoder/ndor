package comp

import (
	"os"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/egoist/mygo"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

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
			notice.Show(feedback.ToneDanger, m.SaveFailed(), err.Error(), 3*time.Second)
		} else {
			notice.Show(feedback.ToneSuccess, m.Saved(), "", 2*time.Second)
		}
	})
}
