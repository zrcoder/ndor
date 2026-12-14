package comp

import (
	"io/fs"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/zrcoder/ndor/cmd/gui/internal/assets"
	"github.com/zrcoder/ndor/cmd/gui/internal/icon"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
)

var docModules = []string{"ndor", "turtle", "flow"}

// HelpConfig configures the Help component.
type HelpConfig struct {
	Module string
	FS     fs.FS
}

// Help owns the docs viewer state.
type Help struct {
	cfg     HelpConfig
	showDoc *ui.Signal[bool]
	tab     *ui.Signal[int]
}

func NewHelp(cfg HelpConfig) *Help {
	tab := 0
	for i, m := range docModules {
		if m == cfg.Module {
			tab = i
			break
		}
	}
	return &Help{cfg: cfg, showDoc: ui.NewSignal(false), tab: ui.NewSignal(tab)}
}

func (h *Help) Open() {
	for i, m := range docModules {
		if m == h.cfg.Module {
			h.tab.Set(i)
			break
		}
	}
	h.showDoc.Set(true)
}

func (h *Help) View() {
	watchChange(h.showDoc.Get, func(v, _ bool) {
		if !v {
			sound.Play(sound.Close)
		}
	})
	ui.Show(h.showDoc.Get, func() {
		m := locales.In(ui.Current().Locale())
		ui.Dialog(h.showDoc, func(panel ui.Element) {
			panel.Style(s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.Padding(8), s.MaxWidth(860))
			panel.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.Gap(8)).Children(func() {
					AnimatedTabs(h.tab, "Ndor", "Turtle", "Flow")
					ui.Spacer()
					ui.ButtonBase().Label(m.Practice()).Style(s.Padding(4, 8), s.Radius(4), s.Hover(s.Background(s.Palette.SurfaceHover))).
						OnClick(func() {
							settingsPractice.Set(!settingsPractice.Get())
							h.showDoc.Set(false)
						}).
						Children(func() {
							ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
								ui.Icon(icon.Must("book-open")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text))
								ui.Text(m.Practice()).Style(s.TextColor(s.Palette.Text))
							})
						})
					ui.ButtonBase().Label(m.Close()).Style(s.Padding(4), s.Radius(4), s.Hover(s.Background(s.Palette.SurfaceHover))).
						OnClick(func() { h.showDoc.Set(false) }).
						Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text)) })
				})
				ui.Dynamic(func() {
					i := h.tab.Get()
					if i < 0 || i >= len(docModules) {
						i = 0
					}
					doc := assets.DocLoader(h.cfg.FS, docModules[i])(ui.Current().Locale())
					ui.ScrollView().Style(s.Width(760), s.Height(560)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(10, 0, 0, 0)).Children(func() {
							markdown.View(doc, &markdown.Options{}).Style(s.Width(s.Fill))
						})
					})
				})
			})
		})
	})
}
