// Package flow compiles XGo diagram code.
package flow

import (
	"strings"

	flowlib "github.com/zrcoder/ndor/internal/core/flow"
	"github.com/zrcoder/ndor/internal/core/flow/xgo"
	"github.com/zrcoder/ndor/internal/core/xgoerr"
)

// Compile runs code and lays out its diagram.
func Compile(code string) (*flowlib.Diagram, *xgoerr.LineError) {
	if strings.TrimSpace(code) == "" {
		return nil, &xgoerr.LineError{Number: -1, Msg: "code is empty"}
	}
	flowlib.Reset()
	if err := xgo.Run(code); err != nil {
		return nil, err
	}
	d, err := flowlib.Build(flowlib.Global)
	if err != nil {
		return nil, &xgoerr.LineError{Number: -1, Msg: err.Error()}
	}
	return d, nil
}
