package turtle

import (
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/ui/editor"

	turtlelib "github.com/zrcoder/ndor/internal/turtle"
)

const (
	assetDir     = "resources/practice/turtle/"
	starterFile  = "starter.xgo"
	solutionFile = "solution.xgo"
	endOfLine    = 999 // a column past the line end clamps to the end
)

// Text is a level string in English and, optionally, Simplified Chinese.
type Text struct {
	En string `json:"en"`
	Zh string `json:"zh-Hans"`
}

// String picks the text for locale, falling back to English.
func (t Text) String(locale string) string {
	if strings.HasPrefix(locale, "zh") && t.Zh != "" {
		return t.Zh
	}
	return t.En
}

// Index is the top-level level list.
type Index struct {
	Title  Text     `json:"title"`
	Levels []string `json:"levels"`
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

// LoadIndex reads only the top-level manifest from the GUI resources.
func LoadIndex(fsys fs.FS) (Index, error) {
	var index Index
	err := decode(fsys, assetDir+"index.json", &index)
	return index, err
}

// LoadLevel reads one level's config and its two code files.
func LoadLevel(fsys fs.FS, id string) (Config, string, string, error) {
	// Absent config fields keep these defaults: origin, facing up, end of line.
	cfg := Config{
		Start:  turtlelib.Start{Angle: 90},
		Cursor: Cursor{Col: endOfLine},
	}
	dir := assetDir + id + "/"
	if err := decode(fsys, dir+"index.json", &cfg); err != nil {
		return cfg, "", "", err
	}
	starter, err := codeFile(fsys, dir, starterFile)
	if err != nil {
		return cfg, "", "", err
	}
	solution, err := codeFile(fsys, dir, solutionFile)
	if err != nil {
		return cfg, "", "", err
	}
	return cfg, starter, solution, nil
}

func codeFile(fsys fs.FS, dir, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("turtle: %s has no code file name", dir)
	}
	data, err := fs.ReadFile(fsys, dir+name)
	if err != nil {
		return "", fmt.Errorf("turtle: %s: %w", dir+name, err)
	}
	return string(data), nil
}

func decode(fsys fs.FS, name string, v any) error {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("turtle: %s: %w", name, err)
	}
	return json.Unmarshal(data, v)
}
