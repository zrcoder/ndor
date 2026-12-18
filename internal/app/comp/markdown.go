package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// Markdown renders a doc with icon-only copy buttons on code blocks.
func Markdown(doc string) *markdown.ViewElement {
	return markdown.View(doc, &markdown.Options{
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
	})
}
