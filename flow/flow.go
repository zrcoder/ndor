// Package flow compiles XGo diagram code.
package flow

import (
	"strings"

	flowlib "github.com/zrcoder/ndor/internal/core/flow"
	"github.com/zrcoder/ndor/internal/core/flow/xgo"
	corexgo "github.com/zrcoder/ndor/internal/core/xgo"
)

// Compile runs code and lays out its diagram.
func Compile(code string) (*flowlib.Diagram, *corexgo.LineError) {
	if strings.TrimSpace(code) == "" {
		return nil, &corexgo.LineError{Number: -1, Msg: "code is empty"}
	}
	c, err := xgo.Run(code)
	if err != nil {
		return nil, err
	}
	d, berr := flowlib.Build(c)
	if berr != nil {
		return nil, &corexgo.LineError{Number: -1, Msg: berr.Error()}
	}
	return d, nil
}
