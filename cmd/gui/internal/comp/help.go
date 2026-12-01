package comp

import (
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/layout"
	"github.com/ELY-Open-Source/CrychicUI/navigation"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

// HelpConfig configures the Help component.
type HelpConfig struct {
	LoadDoc func(locale string, tab int) string
}

// Help owns the docs viewer state.
type Help struct {
	cfg     HelpConfig
	showDoc bool
	docTab  int
}

// NewHelp creates a Help component.
func NewHelp(cfg HelpConfig) *Help {
	return &Help{cfg: cfg}
}

// Open shows the document viewer directly.
func (h *Help) Open() { h.showDoc = true }

// View renders the document modal when open.
func (h *Help) View(c *ui.Context) {
	if !h.showDoc {
		return
	}
	m := locales.In(c.Locale())
	doc := h.cfg.LoadDoc(c.Locale(), h.docTab)

	closeFn := func() {
		sound.Play(sound.Close)
		h.showDoc = false
	}

	if ui.Modal(c, &h.showDoc, func() {
		ui.Column(c).Width(800).Height(600).Radius(12).Background(c.Theme().Surface).Children(func() {
			ui.Row(c).Fill().Height(40).Children(func() {
				if h.docTab > 1 {
					h.docTab = 1
				}
				navigation.UnderlineTabs(c, "pages", []string{m.TabHome(), m.TabApi()}, &h.docTab)
				ui.Spacer(c)
				IconButton(c, IconButtonOption{
					Icon:    icon.Must("x"),
					OnClick: closeFn,
				})
			})
			layout.ScrollArea(c, func() {
				ui.Column(c).Width(760).Padding(10, 0, 0, 0).Children(func() {
					markdown.View(c, doc, &markdown.Options{})
				})
			}).Fill()
		})
	}).Dismissed() {
		closeFn()
	}
}
