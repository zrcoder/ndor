package comp

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/zrcoder/ndor/internal/app/assets"
)

type CopyState struct {
	copied *ui.Signal[bool]
	cancel func()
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
