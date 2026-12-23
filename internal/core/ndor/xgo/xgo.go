// Package xgo interprets ndor XGo code.
package xgo

import (
	_ "github.com/zrcoder/ndor/internal/core/exported/ndor"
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

		. "ndor"
	)

	var (
		_ = math.Pi
		_ rand.Source
		transparent = "transparent"
		preserve = "preserve"
` + prelude.ColorConsts("\t\t") + "\t)\n"

// Run interprets code on top of the ndor prelude.
func Run(code string) *xgoerr.LineError { return xgoerr.Run(code, preCodes) }
