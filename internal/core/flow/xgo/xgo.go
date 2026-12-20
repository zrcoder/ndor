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

		flow "github.com/zrcoder/ndor/api/flow"
	)

	type Node = flow.Node

	var (
		_ = math.Pi
		_ rand.Source
		node = flow.NewNode
		link = flow.Link
		direction = flow.Direction
		style = flow.NewStyle
	)
`

// Run interprets code on top of the flow prelude.
func Run(code string) *xgoerr.LineError { return xgoerr.Run(code, preCodes) }
