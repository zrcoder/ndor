package ndor

import "github.com/zrcoder/ndor/internal/core/classfile"

var ErrEmptyInput = &classfile.LineError{
	Number: -1,
	Msg:    "empty input",
}
