package comp

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/locales"
)

// EndOfLine is a column past the line end, which the editor clamps to the end.
const EndOfLine = 999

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

// Level is one tutorial level: a prompt, starter code and a reference solution.
type Level struct {
	ID       string    `json:"-"`
	Name     LevelText `json:"name"`
	Hint     LevelText `json:"hint"`
	Cursor   Cursor    `json:"cursor"`
	Starter  string    `json:"-"`
	Solution string    `json:"-"`
}

// LevelsIndex is the ordered level list; chapters come from the id's first digit.
type LevelsIndex struct {
	Title LevelText
	Items []Level
}

// LoadLevels reads a tutorial index and every level's text and code. When
// starterOptional is true, a missing starter uses the solution.
func LoadLevels(assetDir string, starterOptional bool) (LevelsIndex, error) {
	var src struct {
		Title  LevelText `json:"title"`
		Levels []string  `json:"levels"`
	}
	if err := assets.DecodeJSON(assetDir+"index.json", &src); err != nil {
		return LevelsIndex{}, err
	}
	idx := LevelsIndex{Title: src.Title}
	for _, id := range src.Levels {
		lv, err := loadLevel(assetDir, id, starterOptional)
		if err != nil {
			return LevelsIndex{}, err
		}
		idx.Items = append(idx.Items, lv)
	}
	return idx, nil
}

// Groups groups the loaded levels by chapter.
func (idx LevelsIndex) Groups() [][]int {
	return LevelGroups(len(idx.Items), func(i int) string { return idx.Items[i].ID })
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

// LevelBar renders the tutorial bar above the canvas. An empty Name renders
// the empty bar used in free mode.
func LevelBar(opt LevelBarOption) {
	m := locales.In(ui.Current().Locale())
	ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(48)).Children(func() {
		if opt.Name == "" {
			ui.Spacer()
			return
		}
		ui.MenuButton(opt.Name, opt.Menu).Style(s.Margin(0, 2, 0, 10))
		HelpPopover(m.Hint(), opt.Hint)
		ui.Spacer()
		IconButton(IconButtonOption{Icon: assets.Icon("rotate-ccw"), OnClick: opt.Reset})
		if opt.Next != nil {
			IconButton(IconButtonOption{Icon: assets.Icon("arrow-right"), OnClick: opt.Next})
		}
	})
}

// LevelBarOption configures the tutorial bar above the canvas.
type LevelBarOption struct {
	Name, Hint string
	Menu       func(*ui.Menu)
	Reset      func()
	Next       func()
}

func loadLevel(assetDir, id string, starterOptional bool) (Level, error) {
	dir := assetDir + id + "/"
	lv := Level{Cursor: Cursor{Col: EndOfLine}}
	if err := assets.DecodeJSON(dir+"index.json", &lv); err != nil {
		return lv, err
	}
	lv.ID = id
	var err error
	if lv.Solution, err = assets.ReadFile(dir + "solution.xgo"); err != nil {
		return lv, err
	}
	if lv.Starter, err = assets.ReadFile(dir + "starter.xgo"); err != nil {
		if !starterOptional {
			return lv, err
		}
		lv.Starter = lv.Solution
	}
	return lv, nil
}
