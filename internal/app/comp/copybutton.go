package comp

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/internal/app/assets"
)

// CopyButton copies code to the clipboard and shows a check mark briefly.
type CopyButton struct {
	Rev
	getContent func() string
	done       time.Time
}

// NewCopyButton creates a CopyButton.
func NewCopyButton(getContent func() string) *CopyButton {
	return &CopyButton{getContent: getContent}
}

// View renders the copy button.
func (b *CopyButton) View() {
	b.Live(func() {
		c := ui.Current()
		copied := !b.done.IsZero() && c.Now().Sub(b.done) < 2*time.Second
		IconButton(IconButtonOption{
			Icon:       assets.Icon("copy"),
			SecondIcon: assets.Icon("check"),
			ShowSecond: copied,
			Label:      "Copy",
			OnClick: func() {
				c.WriteClipboard(b.getContent())
				at := c.Now()
				b.done = at
				b.Bump()
				c.After(2*time.Second, func() {
					if b.done.Equal(at) {
						b.done = time.Time{}
						b.Bump()
					}
				})
			},
		})
	})
}
