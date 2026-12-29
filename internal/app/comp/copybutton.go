package comp

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/font"
)

type CopyState struct {
	copied *ui.Signal[bool]
	cancel func()
}

// Markdown renders a doc with icon-only copy buttons on code blocks.
func Markdown(doc string) *markdown.ViewElement {
	opts := &markdown.Options{
		CodeBlock: func(b *markdown.CodeBlockView) {
			st := NewCopyState()
			ui.Box().
				Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8), s.Overflow(s.Clip)).
				Children(func() {
					b.Body()
					CopyButton("Copy code", true, st, b.Code).
						Style(s.Position(s.Absolute), s.Top(4), s.Right(4), s.Margin(0), s.Padding(2))
				})
		},
	}
	if SketchOn.Peek() {
		opts.Theme = &markdown.Theme{CodeFont: font.Sketch()}
	}
	return markdown.View(doc, opts)
}

func NewCopyState() *CopyState {
	return &CopyState{copied: ui.NewSignal(false)}
}

// CopyButton copies text to the clipboard and shows a check mark briefly.
func CopyButton(label string, ghost bool, st *CopyState, getContent func() string) ui.Element {
	return IconButton(IconButtonOption{
		Icon:       assets.Icon("copy"),
		SecondIcon: assets.Icon("check"),
		ShowSecond: st.copied.Get,
		Label:      label,
		Ghost:      ghost,
		OnClick: func() {
			c := ui.Current()
			c.WriteClipboard(getContent())
			st.copied.Set(true)
			if st.cancel != nil {
				st.cancel()
			}
			st.cancel = c.After(2*time.Second, func() { st.copied.Set(false) })
		},
	})
}
