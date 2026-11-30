// Package jsonviewer shows pasted JSON with CrychicUI's JSON tree.
package jsonviewer

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"io"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/data"
	"github.com/ELY-Open-Source/CrychicUI/icon"
	"github.com/ELY-Open-Source/CrychicUI/sound"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
	"github.com/zrcoder/ndor/cmd/gui/internal/locales"
)

const sample = `{
  "name": "Ada & Grace",
  "active": true,
  "score": 98.5,
  "manager": null,
  "tags": ["math", "engines", null],
  "profile": {
    "city": "London",
    "since": 1843,
    "settings": {"theme": "dark", "notifications": false}
  },
  "projects": [
    {"id": 1, "done": true},
    {"id": 2, "done": false, "notes": "line\nbreak"}
  ]
}`

// App keeps the JSON text and its decoded value.
type App struct {
	editor        *editor.State
	settings      *comp.Settings
	value         any
	open          ui.Selection[string]
	err           string
	parsedVersion uint64
	copyButton    *comp.CopyButton
}

// New builds the viewer with a small example so the tree is visible at once.
func New() *App {
	a := &App{
		editor:   &editor.State{Buffer: editor.NewBuffer(sample)},
		settings: comp.NewSettings(),
	}
	a.editor.Buffer.SetLanguage(editor.LanguageNamed("json"))
	a.editor.SoftWrap = true
	a.open.Add("$")
	a.open.Add("$/projects")
	a.parse()
	a.copyButton = comp.NewCopyButton(func() string { return a.editor.Buffer.String() })
	return a
}

// View renders the tree on the left and the JSON input on the right.
func (a *App) View(c *ui.Context) {
	if a.editor.Buffer.Version() != a.parsedVersion {
		a.parse()
	}
	a.settings.View(c)
	ui.Row(c).Fill().Children(func() {
		ui.Box(c).Grow(1).Fill().Children(func() {
			if a.err != "" {
				ui.Text(c, locales.In(c.Locale()).JsonInvalid()+": "+a.err).
					FontSize(12).TextColor(c.Theme().Danger)
			}
			ui.Scroll(c).Fill().Children(func() {
				if a.value != nil {
					data.JSONTree(c, "JSON", a.value, &a.open, data.JSONTreeOptions{})
				}
			})
		})
		ui.Box(c).Grow(1).Fill().Children(func() {
			ui.Column(c).Fill().Children(func() {
				ui.Row(c).Fill().Height(36).AlignItems(ui.Center).Children(func() {
					comp.IconButton(c, comp.IconButtonOption{
						Icon:    icon.Must("wand-sparkles"),
						OnClick: func() { a.reshapeJSON(true) },
						Primary: true,
					})
					comp.IconButton(c, comp.IconButtonOption{
						Icon:    icon.Must("fold-horizontal"),
						OnClick: func() { a.reshapeJSON(false) },
					})
					ui.Spacer(c)
					a.copyButton.View(c)
					a.settings.Button(c)
				})
				ui.Box(c).Grow(1).Fill().Children(func() {
					a.jsonEditor(c)
				})
			})
		})
	})
}

func (a *App) jsonEditor(c *ui.Context) {
	m := locales.In(c.Locale())
	t := c.Theme()
	ui.Column(c).Fill().Gap(t.Space(2)).Padding(t.Space(3)).Children(func() {
		ui.Box(c).Grow(1).Fill().Children(func() {
			editor.View(c, a.editor).Fill()
		})
		if a.err != "" {
			ui.Text(c, m.JsonInvalid()+": "+a.err).FontSize(12).TextColor(t.Danger)
		}
	})
}

func (a *App) reshapeJSON(pretty bool) {
	text := a.editor.Buffer.String()
	var v any
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	err := dec.Decode(&v)
	if err == nil {
		var extra any
		if dec.Decode(&extra) != io.EOF {
			err = fmt.Errorf("more than one JSON value")
		}
	}
	if err != nil {
		sound.Play(sound.Error)
		return
	}
	var out bytes.Buffer
	src := []byte(strings.TrimSpace(text))
	if pretty {
		err = json.Indent(&out, src, "", "  ")
	} else {
		err = json.Compact(&out, src)
	}
	if err != nil {
		sound.Play(sound.Error)
		return
	}
	a.editor.Buffer.Set(out.String())
	sound.Play(sound.Success)
}

func (a *App) parse() {
	a.parsedVersion = a.editor.Buffer.Version()
	dec := jsontext.NewDecoder(strings.NewReader(a.editor.Buffer.String()), jsontext.AllowDuplicateNames(true))
	var v any
	if err := jsonv2.UnmarshalDecode(dec, &v); err != nil {
		a.err, a.value = err.Error(), nil
		return
	}
	if _, err := dec.ReadToken(); err != io.EOF {
		if err == nil {
			a.err, a.value = "unexpected data after the JSON value", nil
		} else {
			a.err, a.value = err.Error(), nil
		}
		return
	}
	a.err, a.value = "", v
}
