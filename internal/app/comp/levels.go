package comp

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/zrcoder/ndor/internal/app/locales"
)

// LevelText is a level string in English and, optionally, Simplified Chinese.
type LevelText struct {
	En string `json:"en"`
	Zh string `json:"zh-Hans"`
}

// String picks the text for locale, falling back to English.
func (t LevelText) String(locale string) string {
	if strings.HasPrefix(locale, "zh") && t.Zh != "" {
		return t.Zh
	}
	return t.En
}

// Cursor is the 1-based line and column where the editor caret starts.
// An omitted col means the end of the line; an explicit 0 is kept.
type Cursor struct {
	Line int `json:"line"`
	Col  int `json:"col"`
}

// Pos converts to the editor's 0-based position.
func (c Cursor) Pos() editor.Pos {
	return editor.Pos{Line: c.Line - 1, Col: c.Col - 1}
}

// LevelGroups groups level indexes by chapter, from each level id's leading
// digit: 1.03 is chapter one, 2.20 is chapter two.
func LevelGroups(n int, id func(int) string) [][]int {
	var groups [][]int
	for i := range n {
		ch := int(id(i)[0]-'0') - 1
		for len(groups) <= ch {
			groups = append(groups, nil)
		}
		groups[ch] = append(groups[ch], i)
	}
	return groups
}

// LevelsMenu adds one submenu per chapter and marks the selected level.
func LevelsMenu(menu *ui.Menu, groups [][]int, selected int, name func(int) string, pick func(int)) {
	m := locales.In(ui.Current().Locale())
	menu.Style(sketchAttrs()...)
	for ch, items := range groups {
		if len(items) == 0 {
			continue
		}
		menu.Submenu(m.Chapter(ch+1), func(sub *ui.Menu) {
			for _, i := range items {
				item := sub.Item(name(i))
				item.Radio(i == selected)
				item.OnClick(func() { pick(i) })
			}
		})
	}
}
