package comp

import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/zrcoder/ndor/internal/core/prelude"
)

func colorCompletions() []editor.Completion {
	out := make([]editor.Completion, 0, len(prelude.ColorNames)+1)
	out = append(out, editor.Completion{Label: "transparent", Kind: editor.CompletionVariable, Detail: "color"})
	for _, n := range prelude.ColorNames {
		out = append(out, editor.Completion{Label: n, Kind: editor.CompletionVariable, Detail: "color"})
	}
	return out
}

func FlowCompletions() []editor.Completion {
	base := []editor.Completion{
		{Label: "node", Kind: editor.CompletionFunction, Detail: "create node"},
		{Label: "link", Kind: editor.CompletionFunction, Detail: "connect nodes"},
		{Label: "direction", Kind: editor.CompletionFunction, Detail: "set direction"},
		{Label: "sequence", Kind: editor.CompletionFunction, Detail: "sequence diagram"},
		{Label: "autonumber", Kind: editor.CompletionFunction, Detail: "sequence numbers"},
		{Label: "shape", Kind: editor.CompletionMethod, Detail: "set shape"},
		{Label: "icon", Kind: editor.CompletionMethod, Detail: "set icon"},
		{Label: "fill", Kind: editor.CompletionMethod, Detail: "fill color"},
		{Label: "stroke", Kind: editor.CompletionMethod, Detail: "stroke color"},
		{Label: "color", Kind: editor.CompletionMethod, Detail: "text color"},
		{Label: "strokeWidth", Kind: editor.CompletionMethod, Detail: "stroke width"},
		{Label: "style", Kind: editor.CompletionFunction, Detail: "reusable style"},
		{Label: "body", Kind: editor.CompletionMethod, Detail: "container body"},
		{Label: "alt", Kind: editor.CompletionFunction, Detail: "alt block"},
		{Label: "opt", Kind: editor.CompletionFunction, Detail: "opt block"},
		{Label: "loop", Kind: editor.CompletionFunction, Detail: "loop block"},
		{Label: "par", Kind: editor.CompletionFunction, Detail: "par block"},
		{Label: "and", Kind: editor.CompletionFunction, Detail: "par branch"},
		{Label: "else_", Kind: editor.CompletionFunction, Detail: "alt else"},
		{Label: "break_", Kind: editor.CompletionFunction, Detail: "break block"},
		{Label: "critical", Kind: editor.CompletionFunction, Detail: "critical block"},
		{Label: "option", Kind: editor.CompletionFunction, Detail: "critical option"},
		{Label: "box", Kind: editor.CompletionFunction, Detail: "participant box"},
		{Label: "create", Kind: editor.CompletionFunction, Detail: "create participant"},
		{Label: "destroy", Kind: editor.CompletionFunction, Detail: "destroy participant"},
		{Label: "end", Kind: editor.CompletionFunction, Detail: "end block"},
		{Label: "note", Kind: editor.CompletionFunction, Detail: "sequence note"},
		{Label: "activate", Kind: editor.CompletionMethod, Detail: "activate"},
		{Label: "deactivate", Kind: editor.CompletionMethod, Detail: "deactivate"},
		{Label: "rectangle", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "circle", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "diamond", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "oval", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "stadium", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "hexagon", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "cylinder", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "db", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "subroutine", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "parallelogram", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "inv_parallelogram", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "parallelogram_alt", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "trapezoid", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "inv_trapezoid", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "trapezoid_alt", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "asymmetric", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "flag", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "actor", Kind: editor.CompletionVariable, Detail: "shape"},
		{Label: "database", Kind: editor.CompletionVariable, Detail: "icon"},
		{Label: "server", Kind: editor.CompletionVariable, Detail: "icon"},
		{Label: "cloud", Kind: editor.CompletionVariable, Detail: "icon"},
		{Label: "user", Kind: editor.CompletionVariable, Detail: "icon"},
		{Label: "internet", Kind: editor.CompletionVariable, Detail: "icon"},
		{Label: "disk", Kind: editor.CompletionVariable, Detail: "icon"},
		{Label: "left", Kind: editor.CompletionVariable, Detail: "direction"},
		{Label: "right", Kind: editor.CompletionVariable, Detail: "direction"},
		{Label: "up", Kind: editor.CompletionVariable, Detail: "direction"},
		{Label: "down", Kind: editor.CompletionVariable, Detail: "direction"},
		{Label: "boundary", Kind: editor.CompletionVariable, Detail: "type"},
		{Label: "control", Kind: editor.CompletionVariable, Detail: "type"},
		{Label: "entity", Kind: editor.CompletionVariable, Detail: "type"},
		{Label: "collections", Kind: editor.CompletionVariable, Detail: "type"},
		{Label: "queue", Kind: editor.CompletionVariable, Detail: "type"},
		{Label: "cross", Kind: editor.CompletionVariable, Detail: "arrow"},
		{Label: "arrow", Kind: editor.CompletionVariable, Detail: "arrow"},
		{Label: "none", Kind: editor.CompletionVariable, Detail: "value"},
		{Label: "over", Kind: editor.CompletionVariable, Detail: "position"},
	}
	return append(base, colorCompletions()...)
}

func NdorCompletions() []editor.Completion {
	base := []editor.Completion{
		{Label: "rectangle", Kind: editor.CompletionFunction, Detail: "draw rectangle"},
		{Label: "circle", Kind: editor.CompletionFunction, Detail: "draw circle"},
		{Label: "ellipse", Kind: editor.CompletionFunction, Detail: "draw ellipse"},
		{Label: "polygon", Kind: editor.CompletionFunction, Detail: "draw polygon"},
		{Label: "arc", Kind: editor.CompletionFunction, Detail: "draw arc"},
		{Label: "ellipseArc", Kind: editor.CompletionFunction, Detail: "draw ellipse arc"},
		{Label: "bezier", Kind: editor.CompletionFunction, Detail: "draw bezier"},
		{Label: "text", Kind: editor.CompletionFunction, Detail: "draw text"},
		{Label: "color", Kind: editor.CompletionFunction, Detail: "set color"},
		{Label: "fill", Kind: editor.CompletionFunction, Detail: "fill"},
		{Label: "stroke", Kind: editor.CompletionFunction, Detail: "stroke"},
		{Label: "lineWidth", Kind: editor.CompletionFunction, Detail: "line width"},
		{Label: "dash", Kind: editor.CompletionFunction, Detail: "dash"},
		{Label: "clear", Kind: editor.CompletionFunction, Detail: "clear canvas"},
		{Label: "translate", Kind: editor.CompletionFunction, Detail: "translate"},
		{Label: "rotate", Kind: editor.CompletionFunction, Detail: "rotate"},
		{Label: "scale", Kind: editor.CompletionFunction, Detail: "scale"},
		{Label: "push", Kind: editor.CompletionFunction, Detail: "push state"},
		{Label: "pop", Kind: editor.CompletionFunction, Detail: "pop state"},
		{Label: "clip", Kind: editor.CompletionFunction, Detail: "clip"},
		{Label: "from", Kind: editor.CompletionFunction, Detail: "path from"},
		{Label: "to", Kind: editor.CompletionFunction, Detail: "path to"},
		{Label: "preserve", Kind: editor.CompletionVariable, Detail: "fill/stroke mode"},
	}
	return append(base, colorCompletions()...)
}

func TurtleCompletions() []editor.Completion {
	base := []editor.Completion{
		{Label: "step", Kind: editor.CompletionFunction, Detail: "move"},
		{Label: "left", Kind: editor.CompletionFunction, Detail: "turn left"},
		{Label: "right", Kind: editor.CompletionFunction, Detail: "turn right"},
		{Label: "pen", Kind: editor.CompletionFunction, Detail: "pen up/down"},
		{Label: "color", Kind: editor.CompletionFunction, Detail: "set color"},
		{Label: "width", Kind: editor.CompletionFunction, Detail: "line width"},
		{Label: "home", Kind: editor.CompletionFunction, Detail: "go home"},
		{Label: "clear", Kind: editor.CompletionFunction, Detail: "clear"},
		{Label: "up", Kind: editor.CompletionVariable, Detail: "pen up"},
		{Label: "down", Kind: editor.CompletionVariable, Detail: "pen down"},
	}
	return append(base, colorCompletions()...)
}
