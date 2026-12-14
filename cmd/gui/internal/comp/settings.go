package comp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/icon"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
	"github.com/zrcoder/ndor/cmd/gui/internal/sound"
)

var (
	themeVals = []string{"system", "light", "dark"}
	langTags  = []string{"", "en", "zh-Hans"}
	pref      = prefs{Sound: true, Theme: "system"}
)

// prefs are the settings that survive a restart. Practice mode is session
// only: every launch starts in normal mode.
type prefs struct {
	Sound bool   `json:"sound"`
	Theme string `json:"theme"`
}

const prefsName = "settings.json"

// LoadPrefs reads settings and applies sound and theme. Call once at startup.
func LoadPrefs() {
	readPrefs()
	sound.SetEnabled(pref.Sound)
	mygo.Theme.SetSource(mygo.ThemeSource(pref.Theme))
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

var (
	settingsSound    = ui.NewSignal(true)
	settingsPractice = ui.NewSignal(false)
	settingsTheme    = ui.NewSignal(0)
	settingsLang     = ui.NewSignal(0)
	practice         = ui.NewSignal(false)
)

func syncSettings() {
	settingsSound.Set(pref.Sound)
	settingsTheme.Set(max(slices.Index(themeVals, pref.Theme), 0))
	settingsLang.Set(max(slices.Index(langTags, mygo.App.ChosenLocale()), 0))
}

// watchChange skips the first apply (initial signal values).
func watchChange[T comparable](compute func() T, apply func(v, prev T)) {
	first := true
	ui.Watch(compute, func(v, prev T) {
		if first {
			first = false
			return
		}
		apply(v, prev)
	})
}

// WatchSettings follows settings signals and applies/saves changes.
func WatchSettings() {
	watchChange(settingsSound.Get, func(on, _ bool) {
		pref.Sound = on
		sound.SetEnabled(on)
		if on {
			sound.Play(sound.Toggle)
		}
		savePrefs()
	})
	watchChange(settingsPractice.Get, func(on, _ bool) {
		practice.Set(on)
	})
	watchChange(settingsTheme.Get, func(i, _ int) {
		pref.Theme = themeVals[i]
		mygo.Theme.SetSource(mygo.ThemeSource(pref.Theme))
		savePrefs()
	})
	watchChange(settingsLang.Get, func(i, _ int) { mygo.App.SetLocale(langTags[i]) })
}

func toggleSetting(label, iconOn, iconOff string, on *ui.Signal[bool]) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(label)
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Show(on.Get, func() {
				ui.Icon(icon.Must(iconOn)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			}, func() {
				ui.Icon(icon.Must(iconOff)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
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
						ui.Icon(icon.Must(ic)).Style(s.Width(14), s.Height(14))
					}
					ui.Text(text).Style(s.SingleLine(true))
				})
			}
		})
	})
}

var settingsDialogOpen = ui.NewSignal(false)

// OpenSettings opens the settings dialog.
func OpenSettings() {
	syncSettings()
	settingsDialogOpen.Set(true)
}

// SettingsDialog renders the settings dialog.
func SettingsDialog() { settingsView(settingsDialogOpen) }

func settingsView(open *ui.Signal[bool]) {
	watchChange(open.Get, func(v, _ bool) {
		if !v {
			sound.Play(sound.Close)
		}
	})
	ui.Show(open.Get, func() {
		m := locales.In(ui.Current().Locale())
		ui.Dialog(open, func(panel ui.Element) {
			panel.Label(m.Settings()).Style(s.Radius(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Padding(12), s.Gap(12))
			panel.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text(m.Settings()).Style(s.FontSize(16))
					ui.Spacer()
					ui.ButtonBase().Label(m.Close()).Style(s.Padding(4), s.Radius(4), s.Hover(s.Background(s.Palette.SurfaceHover))).
						OnClick(func() { open.Set(false) }).
						Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text)) })
				})
				ui.Row().Style(s.Gap(16), s.Align(s.Start)).Children(func() {
					ui.Column().Style(s.Gap(8)).Children(func() {
						toggleSetting(m.Sound(), "volume-2", "volume-x", settingsSound)
						segments(m.Theme(), settingsTheme, []string{"monitor", "sun", "moon"}, []string{m.System(), m.Light(), m.Dark()})
					})
					ui.Column().Style(s.Gap(8)).Children(func() {
						toggleSetting(m.Practice(), "book-open", "book-open", settingsPractice)
						segments(m.Language(), settingsLang, []string{"monitor", "", ""}, []string{m.System(), "En", "文"})
					})
				})
			})
		})
	})
}
