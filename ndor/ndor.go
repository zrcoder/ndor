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
	ndor.Init()
	if err := xgo.Run(code); err != nil {
		return nil, err
	}
	if err := xgoerr.TakeGlobalErr(); err != nil {
		err.Number = xgoerr.FindLine(code, err.Flag)
		return nil, err
	}
	return ndor.GlobalCtx.Drawing, nil
}
