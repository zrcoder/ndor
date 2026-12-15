// Package xgo interprets flow XGo code.
package xgo

import (
	_ "github.com/zrcoder/ndor/internal/core/exported/github.com/zrcoder/ndor/api/flow"
	"github.com/zrcoder/ndor/internal/core/xgoerr"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/goplus/ixgo/xgobuild"
)

const preCodes = `
	import (
		math "math"
		rand "math/rand"

		. "github.com/zrcoder/ndor/api/flow"
	)

	var (
		_ = math.Pi
		_ rand.Source
	)
`

// Run interprets code on top of the flow prelude.
func Run(code string) *xgoerr.LineError { return xgoerr.Run(code, preCodes) }
