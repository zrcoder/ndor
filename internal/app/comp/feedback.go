package comp

import (
	"time"

	mygo "github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/sound"
)

// Tone is a message's kind.
type Tone uint8

const (
	ToneInfo Tone = iota
	ToneSuccess
	ToneWarning
	ToneDanger
)

// Alert is a feedback alert that closes itself on outside click, Escape or
// through the close function passed to content.
type Alert struct {
	open *ui.Signal[bool]
}

// Open shows the alert.
func (a *Alert) Open() { a.openSignal().Set(true) }

// Close dismisses the alert.
func (a *Alert) Close() { a.close() }

// IsOpen reports whether the alert shows.
func (a *Alert) IsOpen() bool { return a.open != nil && a.open.Get() }

// WatchClose plays the close sound when the alert is dismissed.
func (a *Alert) WatchClose() {
	open := a.openSignal()
	WatchChange(open.Get, func(v, _ bool) {
		if !v {
			sound.Play(sound.Close)
		}
	})
}

// View renders the alert; content receives the function that closes it.
func (a *Alert) View(tone Tone, title, body string, content func(close func())) {
	ui.Dialog(a.openSignal(), func(panel ui.Element) {
		panel.Style(sketchAttrs(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(toneColor(tone)),
			s.Radius(8), s.Padding(16), s.Gap(8), s.MinWidth(320), s.MaxWidth(520))...)
		panel.Children(func() {
			if title != "" {
				ui.Text(title).Style(s.FontWeight(s.Bold))
			}
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				if body != "" {
					ui.Text(body).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1)).Selectable()
				}
				if content != nil {
					content(a.close)
				}
			})
		})
	})
}

func (a *Alert) close() {
	if !a.IsOpen() {
		return
	}
	a.openSignal().Set(false)
}

func (a *Alert) openSignal() *ui.Signal[bool] {
	if a.open == nil {
		a.open = ui.NewSignal(false)
	}
	return a.open
}

// Notice shows a message in the middle of the window for a while.
type Notice struct {
	open        *ui.Signal[bool]
	tone        Tone
	title, body string
	until       time.Time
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

func (n *Notice) sig() *ui.Signal[bool] {
	if n.open == nil {
		n.open = ui.NewSignal(false)
	}
	return n.open
}

// alertBox is a tinted message box: tone colored border, title, body.
func alertBox(tone Tone, title, body string) ui.Element {
	col := toneColor(tone)
	root := ui.Column().Style(sketchAttrs(s.Gap(6), s.Padding(12), s.Radius(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(col))...).Role(ui.RoleStatus).Label(title)
	root.Children(func() {
		if title != "" {
			ui.Text(title).Style(s.FontWeight(s.Bold))
		}
		if body != "" {
			ui.Text(body).Style(s.TextColor(s.Palette.TextMuted))
		}
	})
	return root
}

func toneColor(tone Tone) s.Color {
	switch tone {
	case ToneSuccess:
		return s.Palette.Success
	case ToneWarning:
		return s.Palette.Warning
	case ToneDanger:
		return s.Palette.Danger
	default:
		return s.Palette.Accent
	}
}
