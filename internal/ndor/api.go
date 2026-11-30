package ndor

import "github.com/zrcoder/ndor/internal/xgoerr"

const (
	invalidPars = "invalid parameters"

	colorFlag = "color"
)

var (
	GlobalCtx *Context

	handdrawnStyle bool

	ErrEmptyInput = &xgoerr.LineError{
		Number: -1,
		Msg:    "empty input",
	}
)

func Init() {
	xgoerr.TakeGlobalErr()
	GlobalCtx = NewContext()
	GlobalCtx.SetHanddrawn(handdrawnStyle)
}

// SetHanddrawn turns the hand-drawn style on or off for later compilations.
func SetHanddrawn(on bool) { handdrawnStyle = on }
