package ndor

import (
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"strings"

	"github.com/zrcoder/ndor/cmd/gui/internal/comp"
)

const assetDir = "resources/practice/ndor/"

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

// Level is one tutorial level: a prompt, starter code and a reference solution.
type Level struct {
	ID       string    `json:"-"`
	Name     LevelText `json:"name"`
	Hint     LevelText `json:"hint"`
	Starter  string    `json:"-"`
	Solution string    `json:"-"`
}

// LevelsIndex is the ordered level list; chapters come from the id's first digit.
type LevelsIndex struct {
	Title LevelText
	Items []Level
}

// LoadLevels reads the ndor tutorial index and every level's text and code.
func LoadLevels(fsys fs.FS) (LevelsIndex, error) {
	var src struct {
		Title  LevelText `json:"title"`
		Levels []string  `json:"levels"`
	}
	if err := decode(fsys, assetDir+"index.json", &src); err != nil {
		return LevelsIndex{}, err
	}
	idx := LevelsIndex{Title: src.Title}
	for _, id := range src.Levels {
		lv, err := loadLevel(fsys, id)
		if err != nil {
			return LevelsIndex{}, err
		}
		idx.Items = append(idx.Items, lv)
	}
	return idx, nil
}

func loadLevel(fsys fs.FS, id string) (Level, error) {
	dir := assetDir + id + "/"
	var lv Level
	if err := decode(fsys, dir+"index.json", &lv); err != nil {
		return lv, err
	}
	lv.ID = id
	var err error
	if lv.Starter, err = readCode(fsys, dir+"starter.xgo"); err != nil {
		return lv, err
	}
	if lv.Solution, err = readCode(fsys, dir+"solution.xgo"); err != nil {
		return lv, err
	}
	return lv, nil
}

func readCode(fsys fs.FS, name string) (string, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return "", fmt.Errorf("ndor: %s: %w", name, err)
	}
	return string(data), nil
}

func decode(fsys fs.FS, name string, v any) error {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("ndor: %s: %w", name, err)
	}
	return json.Unmarshal(data, v)
}

// levelGroups groups level indexes by chapter, from each id's leading digit.
func (idx LevelsIndex) levelGroups() [][]int {
	return comp.LevelGroups(len(idx.Items), func(i int) string { return idx.Items[i].ID })
}
