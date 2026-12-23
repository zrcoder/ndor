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
		stadium = "stadium"
		hexagon = "hexagon"
		cylinder = "cylinder"
		db = "db"
		subroutine = "subroutine"
		parallelogram = "parallelogram"
		inv_parallelogram = "inv_parallelogram"
		parallelogram_alt = "parallelogram_alt"
		trapezoid = "trapezoid"
		inv_trapezoid = "inv_trapezoid"
		trapezoid_alt = "trapezoid_alt"
		asymmetric = "asymmetric"
		flag = "flag"
		actor = "actor"

		database = "database"
		server = "server"
		cloud = "cloud"
		user = "user"

		queue = "queue"

		left = "left"
		right = "right"
		up = "up"
		down = "down"
		transparent = "transparent"

		boundary = "boundary"
		control = "control"
		entity = "entity"
		collections = "collections"
		cross = "cross"
		arrow = "arrow"
		none = "none"
		over = "over"
` + prelude.ColorConsts("\t\t") + "\t)\n"

// Run interprets code on top of the flow prelude.
func Run(code string) *xgoerr.LineError { return xgoerr.Run(code, preCodes) }
