package ndor

import "github.com/zrcoder/ndor/internal/app/comp"

const assetDir = "practice/ndor/"

type (
	Level       = comp.Level
	LevelsIndex = comp.LevelsIndex
	LevelText   = comp.LevelText
	Cursor      = comp.Cursor
)

// LoadLevels reads the ndor tutorial index and every level's text and code.
func LoadLevels() (LevelsIndex, error) { return comp.LoadLevels(assetDir, false) }
