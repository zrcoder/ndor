package ndor

import (
	"strings"

	"github.com/zrcoder/ndor/internal/core/ndor"
	"github.com/zrcoder/ndor/internal/core/ndor/xgo"
	"github.com/zrcoder/ndor/internal/core/xgoerr"
)

// Compile executes the code and returns its recorded drawing.
func Compile(code string) (*ndor.Drawing, *xgoerr.LineError) {
	if strings.TrimSpace(code) == "" {
		return nil, ndor.ErrEmptyInput
	}
	c, err := xgo.Run(code)
	if err != nil {
		return nil, err
	}
	return c.Drawing, nil
}
