// Package xgo interprets ndor XGo code.
package xgo

import (
	"github.com/zrcoder/ndor/internal/core/ndor"
	"github.com/zrcoder/ndor/internal/core/xgoerr"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/zrcoder/ndor/internal/core/exported/ndor"
)

const (
	ext     = "_ndor.gox"
	appPath = "github.com/zrcoder/ndor/internal/core/api/ndor"
)

// "preserve" enables `fill preserve`; Preserve keeps the capitalized spelling.
func init() { xgoerr.RegisterClass(ext, "ndor", appPath, "preserve") }

func Run(code string) (*ndor.Context, *xgoerr.LineError) {
	c := ndor.NewContext()
	err := xgoerr.Run(ext, appPath, code, func(a xgoerr.Runner) {
		a.(interface{ SetContext(*ndor.Context) }).SetContext(c)
	})
	if err != nil && err.Flag != "" {
		err.Number = xgoerr.FindLine(code, err.Flag)
	}
	return c, err
}
