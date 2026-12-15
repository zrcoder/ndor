// Package xgo interprets turtle XGo code.
package xgo

import (
	_ "github.com/zrcoder/ndor/internal/core/exported/github.com/zrcoder/ndor/api/turtle"
	"github.com/zrcoder/ndor/internal/core/xgoerr"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/goplus/ixgo/xgobuild"
)

const preCodes = `
import (
	math "math"
	rand "math/rand"

	. "github.com/zrcoder/ndor/api/turtle"
)

var (
	_ = math.Pi
	_ rand.Source
)
`

// Run interprets code; turtle commands collect in the api CmdQueue.
func Run(code string) *xgoerr.LineError { return xgoerr.Run(code, preCodes) }
