// Package xgo interprets turtle XGo code.
package xgo

import (
	_ "github.com/zrcoder/ndor/internal/core/exported/turtle"
	"github.com/zrcoder/ndor/internal/core/prelude"
	"github.com/zrcoder/ndor/internal/core/xgoerr"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/goplus/ixgo/xgobuild"
)

var preCodes = `
import (
	math "math"
	rand "math/rand"

	. "turtle"
)

var (
	_ = math.Pi
	_ rand.Source
	transparent = "transparent"
` + prelude.ColorConsts("\t") + `	up = "up"
	down = "down"
)
`

// Run interprets code; turtle commands collect in the api CmdQueue.
func Run(code string) *xgoerr.LineError { return xgoerr.Run(code, preCodes) }
