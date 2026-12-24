package flow

import (
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/ui/editor"
	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/comp"
)

const (
	assetDir  = "practice/flow/"
	endOfLine = 999 // a column past the line end clamps to the end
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

// pos converts to the editor's 0-based position.
func (c Cursor) pos() editor.Pos {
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

// LoadLevels reads the flow tutorial index and every level's text and code.
func LoadLevels() (LevelsIndex, error) {
	var src struct {
		Title  LevelText `json:"title"`
		Levels []string  `json:"levels"`
	}
	if err := decode(assetDir+"index.json", &src); err != nil {
		return LevelsIndex{}, err
	}
	idx := LevelsIndex{Title: src.Title}
	for _, id := range src.Levels {
		lv, err := loadLevel(id)
		if err != nil {
			return LevelsIndex{}, err
		}
		idx.Items = append(idx.Items, lv)
	}
	return idx, nil
}

func loadLevel(id string) (Level, error) {
	dir := assetDir + id + "/"
	lv := Level{Cursor: Cursor{Col: endOfLine}}
	if err := decode(dir+"index.json", &lv); err != nil {
		return lv, err
	}
	lv.ID = id
	var err error
	if lv.Solution, err = readCode(dir + "solution.xgo"); err != nil {
		return lv, err
	}
	lv.Starter, err = readCode(dir + "starter.xgo")
	if err != nil {
		lv.Starter = lv.Solution
	}
	return lv, nil
}

func readCode(name string) (string, error) {
	data, err := fs.ReadFile(assets.FS, name)
	if err != nil {
		return "", fmt.Errorf("flow: %s: %w", name, err)
	}
	return string(data), nil
}

func decode(name string, v any) error {
	data, err := fs.ReadFile(assets.FS, name)
	if err != nil {
		return fmt.Errorf("flow: %s: %w", name, err)
	}
	return json.Unmarshal(data, v)
}

// levelGroups groups level indexes by chapter, from each id's leading digit.
func (idx LevelsIndex) levelGroups() [][]int {
	return comp.LevelGroups(len(idx.Items), func(i int) string { return idx.Items[i].ID })
}
