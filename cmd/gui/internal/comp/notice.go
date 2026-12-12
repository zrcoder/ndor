package comp

import (
	"time"

	mygo "github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
)

// Notice shows a message in the middle of the window for a while.
type Notice struct {
	Rev
	shown       bool
	tone        Tone
	title, body string
	until       time.Time
}

// Show shows the notice for dur.
func (n *Notice) Show(tone Tone, title, body string, dur time.Duration) {
	n.tone, n.title, n.body, n.shown = tone, title, body, true
	sound.Play(noticeCue(tone))
	n.until = time.Now().Add(dur)
	until := n.until
	n.Bump()
	time.AfterFunc(dur, func() {
		mygo.RunOnMain(func() {
			if !n.until.Equal(until) {
				return
			}
			n.shown = false
			n.Bump()
		})
	})
}

// noticeCue returns the sound of a tone.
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
	n.Live(func() {
		if !n.shown {
			return
		}
		ui.Row().Key("notice").Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Center), s.Justify(s.Center)).PassThrough(true).Children(func() {
			alertBox(n.tone, n.title, n.body).Style(s.MaxWidth(360))
		})
	})
}
