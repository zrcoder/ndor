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
	pref      = prefs{Sound: true, Theme: "system", Sketch: false, ShowProcess: false}
)

// prefs are the settings that survive a restart. Practice mode is session
// only: every launch starts in normal mode.
type prefs struct {
	Sound       bool              `json:"sound"`
	Theme       string            `json:"theme"`
	Sketch      bool              `json:"sketch"`
	ShowProcess bool              `json:"show_process"`
	Keys        map[string]string `json:"keys,omitempty"`
}

// keyBinding is one rebindable shortcut. Keys holds a binding's accelerator
// when it differs from the default, and "none" when it is cleared.
type keyBinding struct {
	id       string
	label    func(locales.Messages) string
	defaults ui.KeyShortcut
}

var keyBindings = []keyBinding{
	{id: "settings", label: locales.Messages.Settings, defaults: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyComma}},
	{id: "run", label: locales.Messages.Run, defaults: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyR}},
	// F1 is the classic help key, and the editor does not bind it.
	{id: "help", label: locales.Messages.Help, defaults: ui.KeyShortcut{Key: ui.KeyF1}},
}

// LoadPrefs reads settings and applies sound, theme, the sketch style and process display.
// Call once at startup.
func LoadPrefs() {
	readPrefs()
	sound.SetEnabled(pref.Sound)
	mygo.Theme.SetSource(mygo.ThemeSource(pref.Theme))
	applySketch(pref.Sketch)
	applyShowProcess(pref.ShowProcess)
}

var (
	shortcutRev       = ui.NewSignal(0)
	settingsRecording = ui.NewSignal(false)
)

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
	WatchChange(settingsShowProcess.Get, func(on, _ bool) {
		pref.ShowProcess = on
		applyShowProcess(on)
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

// OpenSettings opens the settings dialog on the General section.
func OpenSettings() {
	syncSettings()
	settingsTab.Set(0)
	settingsDialogOpen.Set(true)
}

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
			panel.Label(m.Settings()).Style(
				s.Width(s.Percent(90)), s.Height(s.Percent(90)), s.MaxWidth(620), s.MaxHeight(340),
				s.Radius(6), s.Background(s.Palette.Surface), s.Padding(0),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(0), s.Overflow(s.Clip),
			)
			panel.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
					settingsNav(m)
					ui.Box().Style(s.Grow(1), s.Height(s.Fill), s.Padding(8, 8, 8, 0)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(6), s.Background(s.Palette.Background),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Height(44), s.Padding(0, 14), s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Dynamic(func() {
									ui.Text(settingsSectionTitle(m)).Style(s.FontSize(15), s.FontWeight(s.Bold))
								})
								ui.Spacer()
								ui.ButtonBase().Label(m.Close()).Style(s.Padding(4), s.Radius(4), s.Hover(s.Background(s.Palette.SurfaceHover))).
									OnClick(func() { open.Set(false) }).
									Children(func() { ui.Icon(assets.Icon("x")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text)) })
							})
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
							ui.Dynamic(func() {
								if settingsTab.Get() == 0 {
									settingsGeneral(m)
								} else {
									settingsKeyMap(m)
								}
							})
						})
					})
				})
			})
		})
	})
}

const prefsName = "settings.json"

func readPrefs() {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return
	}
	if data, err := os.ReadFile(filepath.Join(dir, prefsName)); err == nil {
		_ = json.Unmarshal(data, &pref)
	}
}

func syncSettings() {
	// syncing keeps the theme/language watchers from playing a cue before any user pick.
	syncing = true
	settingsSound.Set(pref.Sound)
	settingsSketch.Set(pref.Sketch)
	settingsShowProcess.Set(pref.ShowProcess)
	settingsTheme.Set(max(slices.Index(themeVals, pref.Theme), 0))
	settingsLang.Set(max(slices.Index(langTags, mygo.App.ChosenLocale()), 0))
	syncing = false
}

func settingsNav(m locales.Messages) {
	ui.Column().Style(s.Width(156), s.Height(s.Fill), s.Padding(12), s.Gap(4)).Children(func() {
		ui.Text(m.Settings()).Style(s.Padding(4, 6), s.FontSize(15), s.FontWeight(s.Bold))
		ui.Dynamic(func() {
			selected := settingsTab.Get()
			settingsNavItem(m.General(), "settings", 0, selected == 0)
			settingsNavItem(m.KeyMap(), "key-round", 1, selected == 1)
		})
	})
}

var (
	settingsSound       = ui.NewSignal(true)
	settingsPractice    = ui.NewSignal(false)
	settingsTheme       = ui.NewSignal(0)
	settingsLang        = ui.NewSignal(0)
	settingsSketch      = ui.NewSignal(false)
	settingsShowProcess = ui.NewSignal(false)
	settingsTab         = ui.NewSignal(0)
	practice            = ui.NewSignal(false)
	syncing             bool
)

func settingsNavItem(label, icon string, tab int, on bool) {
	attrs := []s.Attr{
		s.Width(s.Fill), s.Padding(7, 10), s.Radius(6), s.Gap(8),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	}
	if on {
		attrs = append(attrs, s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text))
	}
	btn := ui.ButtonBase().Label(label).Style(attrs...).OnClick(func() {
		if settingsTab.Get() != tab {
			settingsTab.Set(tab)
			sound.Play(sound.Select)
		}
	})
	btn.Children(func() {
		ui.Icon(assets.Icon(icon)).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
		ui.Text(label).Style(s.SingleLine(true))
	})
}

func settingsSectionTitle(m locales.Messages) string {
	if settingsTab.Get() == 0 {
		return m.General()
	}
	return m.KeyMap()
}

func settingsGeneral(m locales.Messages) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(8)).Children(func() {
		toggleSetting(m.Sound(), "volume-2", "volume-x", settingsSound)
		toggleSetting(m.Sketch(), "pencil", "pencil", settingsSketch)
		toggleSetting(m.ShowProcess(), "rotate-ccw", "rotate-ccw", settingsShowProcess)
		toggleSetting(m.Practice(), "book-open", "book-open", settingsPractice)
		segments(m.Language(), settingsLang, []string{"monitor", "", ""}, []string{m.System(), "En", "文"})
		segments(m.Theme(), settingsTheme, []string{"monitor", "sun", "moon"}, []string{m.System(), m.Light(), m.Dark()})
	})
}

func toggleSetting(label, iconOn, iconOff string, on *ui.Signal[bool]) {
	ui.Row().Style(s.Width(s.Fill), s.Height(32), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(label).Style(s.Grow(1))
		ui.Show(on.Get, func() {
			ui.Icon(assets.Icon(iconOn)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
		}, func() {
			ui.Icon(assets.Icon(iconOff)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
		})
		ui.Switch(on, " ")
	})
}

func segments(label string, selected *ui.Signal[int], icons, labels []string) {
	ui.Row().Style(s.Width(s.Fill), s.Height(32), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(label).Style(s.Grow(1))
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

func settingsKeyMap(m locales.Messages) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(14), s.Gap(8)).Children(func() {
		for _, b := range keyBindings {
			keyMapRow(m, b)
		}
	})
}

func keyMapRow(m locales.Messages, b keyBinding) {
	id, label := b.id, b.label(m)
	recording := ui.NewSignal(false)
	refused := ui.NewSignal("")
	var field ui.Element
	stop := func() {
		recording.Set(false)
		refused.Set("")
		settingsRecording.Set(false)
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(34), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(label).Style(s.Padding(0, 8), s.FontSize(13), s.TextColor(s.Palette.Text), s.Grow(1))
		ui.Show(func() bool {
			shortcutRev.Get()
			return pref.Keys[id] != ""
		}, func() {
			ui.ButtonBase().Label(m.Reset()).Style(s.Padding(4, 8), s.Radius(4), s.Hover(s.Background(s.Palette.SurfaceHover))).
				OnClick(func() { stop(); rebindShortcut(id, b.defaults) }).
				Children(func() { ui.Text(m.Reset()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted)) })
		})
		field = ui.Box().Focusable().Role(ui.RoleButton).Label(label).Style(
			s.Height(26), s.MinWidth(72), s.Padding(0, 8), s.Radius(4), s.Align(s.Center), s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				if recording.Get() {
					return s.Of(s.Background(s.Palette.SurfacePressed), s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
				}
				return s.Of(s.Background(s.Palette.SurfaceHover))
			}),
		)
		field.OnClick(func() {
			recording.Set(true)
			refused.Set("")
			settingsRecording.Set(true)
			field.Focus()
		})
		field.OnFocus(func(on bool) {
			if !on {
				stop()
			}
		})
		field.OnKey(func(ev ui.KeyEvent) bool {
			if !recording.Peek() {
				return false
			}
			switch {
			case ev.Key == ui.KeyUnknown:
				return true
			case ev.Key == ui.KeyTab && ev.Mods&^ui.Shift == 0:
				return false
			case ev.Key == ui.KeyEscape && ev.Mods == 0:
				stop()
				return true
			case (ev.Key == ui.KeyBackspace || ev.Key == ui.KeyDelete) && ev.Mods == 0:
				rebindShortcut(id, ui.KeyShortcut{})
				sound.Play(sound.Select)
				stop()
				return true
			}
			mods := ev.Mods & (ui.Super | ui.Ctrl | ui.Alt | ui.Shift)
			if mods&^ui.Shift == 0 && (ev.Key < ui.KeyF1 || ev.Key > ui.KeyF12) {
				return true
			}
			k := ui.KeyShortcut{Mods: mods, Key: ev.Key}
			if reservedShortcut(k) {
				refused.Set(m.ShortcutSystem())
				return true
			}
			if other := shortcutOwner(id, k); other != "" {
				refused.Set(m.ShortcutUsed(bindingOf(other).label(m)))
				return true
			}
			rebindShortcut(id, k)
			sound.Play(sound.Select)
			stop()
			return true
		})
		field.Children(func() {
			ui.Text(func() string {
				shortcutRev.Get()
				if recording.Get() {
					if msg := refused.Get(); msg != "" {
						return msg
					}
					return m.PressShortcut()
				}
				if k := shortcutOf(id); !k.IsZero() {
					return k.String()
				}
				return m.Unset()
			}).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.SingleLine(true),
				s.TextColor(func() s.Color {
					switch {
					case recording.Get() && refused.Get() != "":
						return s.Palette.Danger
					case recording.Get() || shortcutOf(id).IsZero():
						return s.Palette.TextMuted
					}
					return s.Palette.Text
				}))
		})
	})
}

func rebindShortcut(id string, k ui.KeyShortcut) {
	b := bindingOf(id)
	if b.id == "" {
		return
	}
	if pref.Keys == nil {
		pref.Keys = map[string]string{}
	}
	switch {
	case k.IsZero():
		pref.Keys[id] = "none"
	case k == b.defaults:
		delete(pref.Keys, id)
	default:
		pref.Keys[id] = k.Accelerator()
	}
	savePrefs()
	shortcutRev.Set(shortcutRev.Peek() + 1)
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

func shortcutOwner(id string, k ui.KeyShortcut) string {
	for _, b := range keyBindings {
		if b.id != id && shortcutOf(b.id) == k {
			return b.id
		}
	}
	return ""
}

func shortcutOf(id string) ui.KeyShortcut {
	if raw, ok := pref.Keys[id]; ok {
		if raw == "none" {
			return ui.KeyShortcut{}
		}
		if k, err := ui.ParseKeyShortcut(raw); err == nil && !reservedShortcut(k) {
			return k
		}
	}
	return bindingOf(id).defaults
}

var settingsDialogOpen = ui.NewSignal(false)

// reservedShortcut reports whether the system takes k before the window
// does: Cmd+H hides the app on macOS.
func reservedShortcut(k ui.KeyShortcut) bool {
	return ui.Cmd == ui.Super && k.Mods == ui.Cmd &&
		slices.Contains([]ui.Key{ui.KeyH, ui.KeyM, ui.KeyQ, ui.KeyW, ui.KeySpace, ui.KeyTab}, k.Key)
}

func bindingOf(id string) keyBinding {
	for _, b := range keyBindings {
		if b.id == id {
			return b
		}
	}
	return keyBinding{}
}
