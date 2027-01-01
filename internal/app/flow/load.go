package flow

import "github.com/zrcoder/ndor/internal/app/comp"

const assetDir = "practice/flow/"

type (
	Level       = comp.Level
	LevelsIndex = comp.LevelsIndex
	LevelText   = comp.LevelText
	Cursor      = comp.Cursor
)

// LoadLevels reads the flow tutorial index and every level's text and code.
func LoadLevels() (LevelsIndex, error) { return comp.LoadLevels(assetDir, true) }
