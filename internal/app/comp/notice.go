package comp

import (
	"time"

	mygo "github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/sound"
)

// Notice shows a message in the middle of the window for a while.
type Notice struct {
	open        *ui.Signal[bool]
	tone        Tone
	title, body string
	until       time.Time
}

func (n *Notice) sig() *ui.Signal[bool] {
	if n.open == nil {
		n.open = ui.NewSignal(false)
	}
	return n.open
}

// Show shows the notice for dur.
func (n *Notice) Show(tone Tone, title, body string, dur time.Duration) {
	n.tone, n.title, n.body = tone, title, body
	sound.Play(noticeCue(tone))
	n.until = time.Now().Add(dur)
	until := n.until
	n.sig().Set(true)
	time.AfterFunc(dur, func() {
		mygo.RunOnMain(func() {
			if !n.until.Equal(until) {
				return
			}
			n.sig().Set(false)
		})
	})
}

func noticeCue(tone Tone) sound.Cue {
	switch tone {
	case ToneSuccess:
		return sound.Success
	case ToneWarning:
		return sound.Warning
	case ToneDanger:
		return sound.Error
	}
	return sound.Notify
}

// View renders the notice while its time lasts.
func (n *Notice) View() {
	ui.Show(n.sig().Get, func() {
		ui.Row().Key("notice").Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center)).PassThrough(true).Children(func() {
			alertBox(n.tone, n.title, n.body).Style(s.MaxWidth(360))
		})
	})
}
