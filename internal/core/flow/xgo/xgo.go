// Package xgo interprets flow XGo code.
package xgo

import (
	flowlib "github.com/zrcoder/ndor/internal/core/flow"
	"github.com/zrcoder/ndor/internal/core/xgoerr"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/zrcoder/ndor/internal/core/exported/flow"
)

const (
	ext     = "_flow.gox"
	appPath = "github.com/zrcoder/ndor/internal/core/api/flow"
)

func init() { xgoerr.RegisterClass(ext, "flow", appPath) }

func Run(code string) (*flowlib.Context, *xgoerr.LineError) {
	c := &flowlib.Context{}
	err := xgoerr.Run(ext, appPath, code, func(a xgoerr.Runner) {
		a.(interface{ SetContext(*flowlib.Context) }).SetContext(c)
	})
	return c, err
}
