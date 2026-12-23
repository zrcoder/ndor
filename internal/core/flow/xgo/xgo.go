// Package xgo interprets flow XGo code.
package xgo

import (
	_ "github.com/zrcoder/ndor/internal/core/exported/flow"
	"github.com/zrcoder/ndor/internal/core/xgoerr"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/goplus/ixgo/xgobuild"
)

const preCodes = `
	import (
		math "math"
		rand "math/rand"

		flow "flow"
	)

	type Node = flow.Node

	var (
		_ = math.Pi
		_ rand.Source
		node = flow.NewNode
		link = flow.Link
		direction = flow.Direction
		sequence = flow.Sequence
		autonumber = flow.Autonumber
		alt = flow.Alt
		else_ = flow.Else
		opt = flow.Opt
		loop = flow.Loop
		par = flow.Par
		and = flow.And
		break_ = flow.Break
		critical = flow.Critical
		option = flow.Option
		box = flow.Box
		end = flow.End
		activate = flow.Activate
		deactivate = flow.Deactivate
		create = flow.Create
		destroy = flow.Destroy
		note = flow.Note
		style = flow.NewStyle
	)
`

// Run interprets code on top of the flow prelude.
func Run(code string) *xgoerr.LineError { return xgoerr.Run(code, preCodes) }
