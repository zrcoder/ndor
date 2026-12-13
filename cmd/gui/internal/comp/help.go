package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/zrcoder/ndor/cmd/gui/internal/icon"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
)

// HelpConfig configures the Help component.
type HelpConfig struct {
	Title   string
	LoadDoc func(locale string) string
}

// Help owns the docs viewer state.
type Help struct {
	cfg     HelpConfig
	showDoc *ui.Signal[bool]
}

func NewHelp(cfg HelpConfig) *Help {
	return &Help{cfg: cfg, showDoc: ui.NewSignal(false)}
}

func (h *Help) Open() { h.showDoc.Set(true) }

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
					if h.cfg.Title != "" {
						ui.Text(h.cfg.Title).Style(s.FontSize(24), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					}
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
					doc := h.cfg.LoadDoc(ui.Current().Locale())
					ui.ScrollView().Style(s.Width(760), s.Height(590)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Padding(10, 0, 0, 0)).Children(func() {
							markdown.View(doc, &markdown.Options{}).Style(s.Width(s.Fill))
						})
					})
				})
			})
		})
	})
}
