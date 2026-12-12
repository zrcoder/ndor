package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
)

// Alert is a feedback alert that closes itself on outside click, Escape or
// through the close function passed to content.
type Alert struct {
	open *ui.Signal[bool]
}

func (a *Alert) openSignal() *ui.Signal[bool] {
	if a.open == nil {
		a.open = ui.NewSignal(false)
	}
	return a.open
}

// Open shows the alert.
func (a *Alert) Open() { a.openSignal().Set(true) }

// IsOpen reports whether the alert shows.
func (a *Alert) IsOpen() bool { return a.open != nil && a.open.Get() }

// Close dismisses the alert.
func (a *Alert) Close() { a.close() }

func (a *Alert) close() {
	if !a.IsOpen() {
		return
	}
	a.openSignal().Set(false)
}

// WatchClose plays the close sound when the alert is dismissed.
func (a *Alert) WatchClose() {
	open := a.openSignal()
	first := true
	ui.Watch(open.Get, func(v, _ bool) {
		if first {
			first = false
			return
		}
		if !v {
			sound.Play(sound.Close)
		}
	})
}

// View renders the alert; content receives the function that closes it.
func (a *Alert) View(tone Tone, title, body string, content func(close func())) {
	ui.Dialog(a.openSignal(), func(panel ui.Element) {
		panel.Style(s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(toneColor(tone)),
			s.Radius(8), s.Padding(16), s.Gap(8), s.MinWidth(320), s.MaxWidth(520))
		panel.Children(func() {
			if title != "" {
				ui.Text(title).Style(s.FontWeight(s.Bold))
			}
			ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
				if body != "" {
					ui.Text(body).Style(s.TextColor(s.Palette.TextMuted), s.Grow(1))
				}
				if content != nil {
					content(a.close)
				}
			})
		})
	})
}
