package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tone is a message's kind.
type Tone uint8

// The four tones.
const (
	ToneInfo Tone = iota
	ToneSuccess
	ToneWarning
	ToneDanger
)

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

// alertBox is a tinted message box: tone colored border, title, body.
func alertBox(tone Tone, title, body string) ui.Element {
	col := toneColor(tone)
	root := ui.Column().Style(s.Gap(6), s.Padding(12), s.Radius(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(col)).Role(ui.RoleStatus).Label(title)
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
