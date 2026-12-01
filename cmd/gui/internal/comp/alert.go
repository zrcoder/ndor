package comp

import (
	"github.com/ELY-Open-Source/CrychicUI/feedback"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
)

// Alert is a feedback alert that closes itself on outside click, Escape or
// through the close function passed to content.
type Alert struct {
	open bool
}

// Open shows the alert.
func (a *Alert) Open() { a.open = true }

// IsOpen reports whether the alert shows.
func (a *Alert) IsOpen() bool { return a.open }

// Close dismisses the alert.
func (a *Alert) Close() { a.close() }

func (a *Alert) close() {
	if !a.open {
		return
	}
	a.open = false
	sound.Play(sound.Close)
}

// View renders the alert; content receives the function that closes it.
func (a *Alert) View(c *ui.Context, tone feedback.Tone, title, body string, content func(close func())) {
	open := a.open
	ui.DialogBase(c, &open, func(_ ui.Element, _ ui.Element) {
		alert := feedback.Alert(c, tone, title, body).MaxWidth(c.Theme().Space(90)).Background(c.Theme().Background)
		if content != nil {
			alert.Children(func() { content(a.close) })
		}
	})
	if a.open && !open {
		a.close()
	}
}
