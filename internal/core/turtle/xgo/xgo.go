// Package xgo interprets turtle XGo code.
package xgo

import (
	api "github.com/zrcoder/ndor/internal/core/api/turtle"
	"github.com/zrcoder/ndor/internal/core/classfile"
	corexgo "github.com/zrcoder/ndor/internal/core/xgo"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/zrcoder/ndor/internal/core/exported/turtle"
)

const (
	ext     = "_turtle.gox"
	appPath = "github.com/zrcoder/ndor/internal/core/api/turtle"
)

func Run(code string) ([]api.Cmd, *corexgo.LineError) {
	var cmds []api.Cmd
	err := corexgo.Run(ext, appPath, code, func(a corexgo.Runner) {
		classfile.Bind(a, &cmds)
	})
	if err != nil && err.Flag != "" {
		err.Number = corexgo.FindLine(code, err.Flag)
	}
	return cmds, err
}

func init() { corexgo.RegisterClass(ext, "turtle", appPath) }
