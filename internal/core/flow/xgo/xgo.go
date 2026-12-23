// Package xgo interprets flow XGo code.
package xgo

import (
	_ "github.com/zrcoder/ndor/internal/core/exported/flow"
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

		rectangle = "rectangle"
		circle = "circle"
		diamond = "diamond"
		oval = "oval"
		hexagon = "hexagon"
		cylinder = "cylinder"
		person = "person"
		step = "step"
		queue = "queue"
		parallelogram = "parallelogram"
		trapezoid = "trapezoid"
		subroutine = "subroutine"
		database = "database"
		server = "server"
		cloud = "cloud"
		user = "user"
		actor = "actor"
` + prelude.ColorConsts("\t\t") + "\t)\n"

// Run interprets code on top of the flow prelude.
func Run(code string) *xgoerr.LineError { return xgoerr.Run(code, preCodes) }
