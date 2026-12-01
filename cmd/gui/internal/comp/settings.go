package comp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/ELY-Open-Source/CrychicUI/choice"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/overlay"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/ELY-Open-Source/CrychicUI/typography"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

var (
	themeVals = []string{"system", "light", "dark"}
	langTags  = []string{"", "en", "zh-Hans"}
)

// prefs is the settings file all tools share; language stays with mygo.
type prefs struct {
	Sound    bool   `json:"sound"`
	Theme    string `json:"theme"`
	Practice bool   `json:"practice"`
}

var pref = prefs{Sound: true, Theme: "system"}

const prefsName = "settings.json"

// LoadPrefs reads the settings file and applies sound and theme. Call once at
// startup, before the first frame.
func LoadPrefs() {
	readPrefs()
	sound.SetEnabled(pref.Sound)
	mygo.Theme.SetSource(mygo.ThemeSource(pref.Theme))
}

// readPrefs reads the settings file into pref, keeping defaults on failure.
func readPrefs() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	if data, err := os.ReadFile(filepath.Join(dir, prefsName)); err == nil {
		_ = json.Unmarshal(data, &pref)
	}
}

// savePrefs writes the settings file; a failure keeps the last file.
func savePrefs() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	data, _ := json.Marshal(pref)
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, prefsName), data, 0o644)
}

// toggleSetting renders a labeled icon + toggle and reports a flip.
func toggleSetting(c *ui.Context, label, iconOn, iconOff string, on *bool) bool {
	t := c.Theme()
	changed := false
	ui.Column(c).Gap(t.Space(1)).Children(func() {
		typography.Label(c, label, typography.LabelOptions{})
		ui.Row(c).AlignItems(ui.Center).Gap(t.Space(2)).Children(func() {
			ic := iconOff
			if *on {
				ic = iconOn
			}
			ui.Icon(c, icon.Must(ic)).Size(16, 16).TextColor(t.TextMuted)
			changed = choice.Toggle(c, " ", on).Changed()
		})
	})
	return changed
}

// settingsView renders the settings modal while open; each change persists.
func settingsView(c *ui.Context, open *bool) {
	if !*open {
		return
	}
	m, t := locales.In(c.Locale()), c.Theme()
	themeIdx := max(slices.Index(themeVals, pref.Theme), 0)
	langIdx := max(slices.Index(langTags, mygo.App.ChosenLocale()), 0)
	lang0 := langIdx

	overlay.Modal(c, m.Settings(), open, overlay.ModalOptions{Close: m.Close()}, func() {
		ui.Grid(c).Columns(2).Gap(t.Space(4)).Children(func() {
			// Sound and tutorial toggles share the first row, one per column.
			if toggleSetting(c, m.Sound(), "volume-2", "volume-x", &pref.Sound) {
				sound.SetEnabled(pref.Sound)
				if pref.Sound {
					sound.Play(sound.Toggle)
				}
				savePrefs()
			}
			if toggleSetting(c, m.Practice(), "book-open", "book-open", &pref.Practice) {
				savePrefs()
			}

			// Theme.
			ui.Column(c).Gap(t.Space(1)).Children(func() {
				typography.Label(c, m.Theme(), typography.LabelOptions{})
				if choice.IconSegments(c, m.Theme(), []choice.SegmentItem{
					{Label: m.System(), Icon: "monitor"},
					{Label: m.Light(), Icon: "sun"},
					{Label: m.Dark(), Icon: "moon"},
				}, &themeIdx).Changed() {
					pref.Theme = themeVals[themeIdx]
					mygo.Theme.SetSource(mygo.ThemeSource(pref.Theme))
					savePrefs()
				}
			})

			// Language mixes an icon for System with short text labels.
			ui.Column(c).Gap(t.Space(1)).Children(func() {
				typography.Label(c, m.Language(), typography.LabelOptions{})
				mixedSegments(c, m.Language(), []choice.SegmentItem{
					{Label: m.System(), Icon: "monitor"},
					{Label: "En"}, {Label: "文"},
				}, &langIdx)
			})
		})
	})

	if langIdx != lang0 {
		mygo.App.SetLocale(langTags[langIdx])
	}
}
