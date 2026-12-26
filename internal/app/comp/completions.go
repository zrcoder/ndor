package comp

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/zrcoder/ndor/internal/core/prelude"
)

func FlowCompletions() []editor.Completion {
	base := []editor.Completion{
		funcCompletion("node", "create node"),
		funcCompletion("link", "connect nodes"),
		funcCompletion("direction", "set direction"),
		funcCompletion("sequence", "sequence diagram"),
		funcCompletion("autonumber", "sequence numbers"),
		methodCompletion("shape", "set shape"),
		methodCompletion("icon", "set icon"),
		methodCompletion("fill", "fill color"),
		methodCompletion("stroke", "stroke color"),
		methodCompletion("color", "text color"),
		methodCompletion("strokeWidth", "stroke width"),
		funcCompletion("style", "reusable style"),
		methodCompletion("body", "container body"),
		funcCompletion("alt", "alt block"),
		funcCompletion("opt", "opt block"),
		funcCompletion("loop", "loop block"),
		funcCompletion("par", "par block"),
		funcCompletion("and", "par branch"),
		funcCompletion("else_", "alt else"),
		funcCompletion("break_", "break block"),
		funcCompletion("critical", "critical block"),
		funcCompletion("option", "critical option"),
		funcCompletion("box", "participant box"),
		funcCompletion("create", "create participant"),
		funcCompletion("destroy", "destroy participant"),
		funcCompletion("end", "end block"),
		funcCompletion("note", "sequence note"),
		methodCompletion("activate", "activate"),
		methodCompletion("deactivate", "deactivate"),
	}
	for _, s := range []string{
		"rectangle", "circle", "diamond", "oval", "stadium", "hexagon",
		"cylinder", "db", "subroutine", "parallelogram", "inv_parallelogram",
		"parallelogram_alt", "trapezoid", "inv_trapezoid", "trapezoid_alt",
		"asymmetric", "flag", "actor",
	} {
		base = append(base, varCompletion(s, "shape"))
	}
	for _, d := range []string{"left", "right", "up", "down"} {
		base = append(base, varCompletion(d, "direction"))
	}
	for _, t := range []string{"boundary", "control", "entity", "collections"} {
		base = append(base, varCompletion(t, "type"))
	}
	for _, a := range []string{"cross", "arrow"} {
		base = append(base, varCompletion(a, "arrow"))
	}
	base = append(base, varCompletion("none", "value"), varCompletion("over", "position"))
	for _, name := range prelude.FlowIconConstants {
		base = append(base, varCompletion(name, "icon"))
	}
	return append(base, colorCompletions()...)
}

func NdorCompletions() []editor.Completion {
	base := []editor.Completion{
		funcCompletion("rectangle", "draw rectangle"),
		funcCompletion("circle", "draw circle"),
		funcCompletion("ellipse", "draw ellipse"),
		funcCompletion("polygon", "draw polygon"),
		funcCompletion("arc", "draw arc"),
		funcCompletion("ellipseArc", "draw ellipse arc"),
		funcCompletion("bezier", "draw bezier"),
		funcCompletion("text", "draw text"),
		funcCompletion("color", "set color"),
		funcCompletion("fill", "fill"),
		funcCompletion("stroke", "stroke"),
		funcCompletion("lineWidth", "line width"),
		funcCompletion("dash", "dash"),
		funcCompletion("clear", "clear canvas"),
		funcCompletion("translate", "translate"),
		funcCompletion("rotate", "rotate"),
		funcCompletion("scale", "scale"),
		funcCompletion("push", "push state"),
		funcCompletion("pop", "pop state"),
		funcCompletion("clip", "clip"),
		funcCompletion("from", "path from"),
		funcCompletion("to", "path to"),
		varCompletion("preserve", "fill/stroke mode"),
	}
	return append(base, colorCompletions()...)
}

func TurtleCompletions() []editor.Completion {
	base := []editor.Completion{
		funcCompletion("step", "move"),
		funcCompletion("left", "turn left"),
		funcCompletion("right", "turn right"),
		funcCompletion("pen", "pen up/down"),
		funcCompletion("color", "set color"),
		funcCompletion("width", "line width"),
		funcCompletion("home", "go home"),
		funcCompletion("clear", "clear"),
		varCompletion("up", "pen up"),
		varCompletion("down", "pen down"),
	}
	return append(base, colorCompletions()...)
}

func methodCompletion(label, detail string) editor.Completion {
	return editor.Completion{Label: label, Kind: editor.CompletionMethod, Detail: detail}
}

func funcCompletion(label, detail string) editor.Completion {
	return editor.Completion{Label: label, Kind: editor.CompletionFunction, Detail: detail}
}

func colorCompletions() []editor.Completion {
	out := make([]editor.Completion, 0, len(prelude.ColorNames)+1)
	out = append(out, varCompletion("transparent", "color"))
	for _, n := range prelude.ColorNames {
		out = append(out, varCompletion(n, "color"))
	}
	return out
}

func varCompletion(label, detail string) editor.Completion {
	return editor.Completion{Label: label, Kind: editor.CompletionVariable, Detail: detail}
}
