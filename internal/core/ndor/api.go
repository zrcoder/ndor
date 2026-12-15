package ndor

import "github.com/zrcoder/ndor/internal/core/xgoerr"

const (
	invalidPars = "invalid parameters"

	colorFlag = "color"
)

var (
	GlobalCtx *Context

	ErrEmptyInput = &xgoerr.LineError{
		Number: -1,
		Msg:    "empty input",
	}
)

func Init() {
	xgoerr.TakeGlobalErr()
	GlobalCtx = NewContext()
}
