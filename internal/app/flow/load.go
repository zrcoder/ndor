package flow

import (
	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/comp"
)

const (
	assetDir  = "practice/flow/"
	endOfLine = 999 // a column past the line end clamps to the end
)

type (
	LevelText = comp.LevelText
	Cursor    = comp.Cursor
)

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
	if err := assets.DecodeJSON(assetDir+"index.json", &src); err != nil {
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
	if err := assets.DecodeJSON(dir+"index.json", &lv); err != nil {
		return lv, err
	}
	lv.ID = id
	var err error
	if lv.Solution, err = assets.ReadFile(dir + "solution.xgo"); err != nil {
		return lv, err
	}
	lv.Starter, err = assets.ReadFile(dir + "starter.xgo")
	if err != nil {
		lv.Starter = lv.Solution
	}
	return lv, nil
}

// levelGroups groups level indexes by chapter, from each id's leading digit.
func (idx LevelsIndex) levelGroups() [][]int {
	return comp.LevelGroups(len(idx.Items), func(i int) string { return idx.Items[i].ID })
}
