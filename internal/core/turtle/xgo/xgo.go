// Package xgo interprets turtle XGo code.
package xgo

import (
	api "github.com/zrcoder/ndor/internal/core/api/turtle"
	"github.com/zrcoder/ndor/internal/core/xgoerr"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/zrcoder/ndor/internal/core/exported/turtle"
)

const (
	ext     = "_turtle.gox"
	appPath = "github.com/zrcoder/ndor/internal/core/api/turtle"
)

func init() { xgoerr.RegisterClass(ext, "turtle", appPath) }

func Run(code string) ([]api.Cmd, *xgoerr.LineError) {
	var cmds []api.Cmd
	err := xgoerr.Run(ext, appPath, code, func(a xgoerr.Runner) {
		a.(interface{ SetCmds(*[]api.Cmd) }).SetCmds(&cmds)
	})
	if err != nil && err.Flag != "" {
		err.Number = xgoerr.FindLine(code, err.Flag)
	}
	return cmds, err
}
