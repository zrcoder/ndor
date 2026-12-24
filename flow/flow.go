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
	c, err := xgo.Run(code)
	if err != nil {
		return nil, err
	}
	d, berr := flowlib.Build(c)
	if berr != nil {
		return nil, &xgoerr.LineError{Number: -1, Msg: berr.Error()}
	}
	return d, nil
}
