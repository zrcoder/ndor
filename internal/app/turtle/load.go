package turtle

import (
	"github.com/zrcoder/ndor/internal/app/assets"
	"github.com/zrcoder/ndor/internal/app/comp"
	turtlelib "github.com/zrcoder/ndor/internal/core/turtle"
)

const (
	assetDir  = "practice/turtle/"
	endOfLine = 999 // a column past the line end clamps to the end
)

type (
	Text   = comp.LevelText
	Cursor = comp.Cursor
)

// Index is the top-level level list.
type Index struct {
	Title  Text     `json:"title"`
	Levels []string `json:"levels"`
}

// Config is one level: turtle data plus its text.
type Config struct {
	turtlelib.Level
	Name   Text   `json:"name"`
	Cursor Cursor `json:"cursor"`
	Hint   Text   `json:"hint"`
	Limits struct {
		Steps int `json:"steps"`
		Lines int `json:"lines"`
	} `json:"limits"`
}

// LoadIndex reads only the top-level manifest from the GUI assets.
func LoadIndex() (Index, error) {
	var index Index
	err := assets.DecodeJSON(assetDir+"index.json", &index)
	return index, err
}

// LoadLevel reads one level's config and its two code files.
func LoadLevel(id string) (Config, string, string, error) {
	// Absent config fields keep these defaults: origin, facing up, end of line.
	cfg := Config{
		Start:  turtlelib.Start{Angle: 90},
		Cursor: Cursor{Col: endOfLine},
	}
	dir := assetDir + id + "/"
	if err := assets.DecodeJSON(dir+"index.json", &cfg); err != nil {
		return cfg, "", "", err
	}
	starter, err := assets.ReadFile(dir + "starter.xgo")
	if err != nil {
		return cfg, "", "", err
	}
	solution, err := assets.ReadFile(dir + "solution.xgo")
	if err != nil {
		return cfg, "", "", err
	}
	return cfg, starter, solution, nil
}
