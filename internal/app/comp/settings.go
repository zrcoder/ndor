package comp

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/locales"
	"github.com/zrcoder/ndor/internal/app/sound"
)

var (
	themeVals = []string{"system", "light", "dark"}
	langTags  = []string{"", "en", "zh-Hans"}
	pref      = prefs{Sound: true, Theme: "system", Sketch: true}
)

// prefs are the settings that survive a restart. Practice mode is session
// only: every launch starts in normal mode.
type prefs struct {
	Sound  bool   `json:"sound"`
	Theme  string `json:"theme"`
	Sketch bool   `json:"sketch"`
}

const prefsName = "settings.json"

// LoadPrefs reads settings and applies sound, theme and the sketch style. Call once at
// startup.
func LoadPrefs() {
	readPrefs()
	sound.SetEnabled(pref.Sound)
	mygo.Theme.SetSource(mygo.ThemeSource(pref.Theme))
	applySketch(pref.Sketch)
}

// WatchSettings follows settings signals and applies/saves changes.
func WatchSettings() {
	WatchChange(settingsSound.Get, func(on, _ bool) {
		pref.Sound = on
		sound.SetEnabled(on)
		if on && !syncing {
			sound.Play(sound.Toggle)
		}
		savePrefs()
	})
	WatchChange(settingsPractice.Get, func(on, _ bool) {
		practice.Set(on)
		sound.Play(sound.Toggle)
	})
	WatchChange(settingsSketch.Get, func(on, _ bool) {
		pref.Sketch = on
		applySketch(on)
		if !syncing {
			sound.Play(sound.Toggle)
		}
		savePrefs()
	})
	WatchChange(settingsTheme.Get, func(i, _ int) {
		pref.Theme = themeVals[i]
		mygo.Theme.SetSource(mygo.ThemeSource(pref.Theme))
		if !syncing {
			sound.Play(sound.Select)
		}
		savePrefs()
	})
	WatchChange(settingsLang.Get, func(i, _ int) {
		mygo.App.SetLocale(langTags[i])
		if !syncing {
			sound.Play(sound.Select)
		}
	})
	WatchChange(settingsDialogOpen.Get, func(v, _ bool) {
		if !v {
			sound.Play(sound.Close)
		}
	})
}

// OpenSettings opens the settings dialog.
func OpenSettings() {
	syncSettings()
	settingsDialogOpen.Set(true)
}

var (
	settingsSound    = ui.NewSignal(true)
	settingsPractice = ui.NewSignal(false)
	settingsTheme    = ui.NewSignal(0)
	settingsLang     = ui.NewSignal(0)
	settingsSketch   = ui.NewSignal(false)
	practice         = ui.NewSignal(false)
	syncing          bool
)

// WatchSketch calls fn after the app starts drawing in its sketch style, or stops. Watch it
// before the drawings are made, so that the setting is applied first.
func WatchSketch(fn func()) {
	WatchChange(settingsSketch.Get, func(_, _ bool) { fn() })
}

// SettingsDialog renders the settings dialog.
func SettingsDialog() {
	open := settingsDialogOpen
	ui.Show(open.Get, func() {
		m := locales.In(ui.Current().Locale())
		ui.Dialog(open, func(panel ui.Element) {
			panel.Label(m.Settings()).Style(sketchAttrs(s.Radius(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(12), s.Gap(12))...)
			panel.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text(m.Settings()).Style(s.FontSize(16))
					ui.Spacer()
					ui.ButtonBase().Label(m.Close()).Style(s.Padding(4), s.Radius(4), s.Hover(s.Background(s.Palette.SurfaceHover))).
						OnClick(func() { open.Set(false) }).
						Children(func() { ui.Icon(assets.Icon("x")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text)) })
				})
				ui.Row().Style(s.Gap(16), s.Align(s.End)).Children(func() {
					toggleSetting(m.Sound(), "volume-2", "volume-x", settingsSound)
					toggleSetting(m.Sketch(), "pencil", "pencil", settingsSketch)
					toggleSetting(m.Practice(), "book-open", "book-open", settingsPractice)
				})
				// The theme and the language share a row: their segments are wide.
				ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
					segments(m.Theme(), settingsTheme, []string{"monitor", "sun", "moon"}, []string{m.System(), m.Light(), m.Dark()})
					segments(m.Language(), settingsLang, []string{"monitor", "", ""}, []string{m.System(), "En", "文"})
				})
			})
		})
	})
}

func readPrefs() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	if data, err := os.ReadFile(filepath.Join(dir, prefsName)); err == nil {
		_ = json.Unmarshal(data, &pref)
	}
}

func savePrefs() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	data, _ := json.Marshal(pref)
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, prefsName), data, 0o644)
}

func syncSettings() {
	// syncing keeps the theme/language watchers from playing a cue before any user pick.
	syncing = true
	settingsSound.Set(pref.Sound)
	settingsSketch.Set(pref.Sketch)
	settingsTheme.Set(max(slices.Index(themeVals, pref.Theme), 0))
	settingsLang.Set(max(slices.Index(langTags, mygo.App.ChosenLocale()), 0))
	syncing = false
}

var settingsDialogOpen = ui.NewSignal(false)

func toggleSetting(label, iconOn, iconOff string, on *ui.Signal[bool]) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(label)
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Show(on.Get, func() {
				ui.Icon(assets.Icon(iconOn)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			}, func() {
				ui.Icon(assets.Icon(iconOff)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			})
			ui.Switch(on, " ")
		})
	})
}

func segments(label string, selected *ui.Signal[int], icons, labels []string) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(label)
		p := ui.SegmentedBase(selected)
		p.Group.Style(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Padding(2), s.Gap(2), s.Radius(6),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		p.Group.Children(func() {
			for i, text := range labels {
				ic := icons[i]
				p.Segment().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Padding(4, 8), s.Gap(4), s.Radius(4),
					s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
					s.Checked(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
				).Label(text).Children(func() {
					if ic != "" {
						ui.Icon(assets.Icon(ic)).Style(s.Width(14), s.Height(14))
					}
					ui.Text(text).Style(s.SingleLine(true))
				})
			}
		})
	})
}
