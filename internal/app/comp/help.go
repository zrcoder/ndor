package comp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/locales"
	"github.com/zrcoder/ndor/internal/app/sound"
)

var docModules = []string{"ndor", "turtle", "flow"}

// HelpConfig configures the Help component.
type HelpConfig struct {
	Module string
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
	WatchChange(h.showDoc.Get, func(v, _ bool) {
		if !v {
			sound.Play(sound.Close)
		}
	})
	ui.Show(h.showDoc.Get, func() {
		ctx := ui.Current()
		m := locales.In(ctx.Locale())
		ui.Dialog(h.showDoc, func(panel ui.Element) {
			panel.Style(s.Radius(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Accent), s.Padding(8),
				s.Width(s.Percent(90)), s.Height(s.Percent(90)), s.MaxWidth(860), s.MaxHeight(760))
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
								ui.Icon(assets.Icon("book-open")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text))
								ui.Text(m.Practice()).Style(s.TextColor(s.Palette.Text))
							})
						})
					ui.ButtonBase().Label("GitHub").Style(s.Padding(4), s.Radius(4), s.Hover(s.Background(s.Palette.SurfaceHover))).
						OnClick(func() { ctx.OpenURL("https://github.com/zrcoder/ndor") }).
						Children(func() { ui.Icon(assets.Icon("github")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text)) })
					ui.ButtonBase().Label(m.Close()).Style(s.Padding(4), s.Radius(4), s.Hover(s.Background(s.Palette.SurfaceHover))).
						OnClick(func() { h.showDoc.Set(false) }).
						Children(func() { ui.Icon(assets.Icon("x")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text)) })
				})
				ui.Dynamic(func() {
					i := h.tab.Get()
					if i < 0 || i >= len(docModules) {
						i = 0
					}
					doc := assets.DocLoader(docModules[i])(ui.Current().Locale())
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
						Markdown(doc).Style(s.Width(s.Fill))
					})
				})
			})
		})
	})
}

// HelpPopover is a "?" button whose help shows while it is hovered or
// focused.
func HelpPopover(label, help string) ui.Element {
	b := ui.ButtonBase().Label(label).Style(s.Padding(4), s.Radius(999),
		s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
	b.Children(func() {
		ui.Icon(assets.Icon("circle-question-mark")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	})
	ui.TooltipBase(b, label, func(tip ui.Element) {
		tip.Style(s.Radius(6), s.Background(s.RGB(30, 30, 30)), s.Padding(8))
		tip.Children(func() {
			ui.Text(help).Style(s.MaxWidth(260), s.TextColor(s.RGB(255, 255, 255)))
		})
	})
	return b
}
