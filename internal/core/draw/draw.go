// Package draw defines the drawing surface used by ndor's XGo App.
package draw

import (
	icolor "image/color"
	"math"

	"github.com/zrcoder/ndor/internal/core/classfile"
	"github.com/zrcoder/ndor/internal/core/parse"
)

const (
	invalidPars = "invalid parameters"
	colorFlag   = "color"
)

// Radians converts degrees to radians.
func Radians(angle float64) float64 { return angle * math.Pi / 180 }

// Context is the drawing surface App methods draw on.
type Context interface {
	SetRGBA255(r, g, b, a int)
	DrawRectangle(x, y, w, h float64)
	DrawRoundedRectangle(x, y, w, h, r float64)
	DrawCircle(x, y, r float64)
	DrawEllipse(x, y, rx, ry float64)
	DrawArc(x, y, r, angle1, angle2 float64)
	DrawEllipticalArc(x, y, rx, ry, angle1, angle2 float64)
	DrawRegularPolygon(n int, x, y, r, rotation float64)
	DrawString(str string, x, y float64, textSize ...float64)
	MoveTo(x, y float64)
	LineTo(x, y float64)
	QuadraticTo(x1, y1, x2, y2 float64)
	CubicTo(x1, y1, x2, y2, x3, y3 float64)
	SetDash(dashes ...float64)
	SetLineWidth(width float64)
	Fill()
	FillPreserve()
	Stroke()
	StrokePreserve()
	Clear()
	Clip()
	Push()
	Pop()
	Translate(x, y float64)
	Scale(x, y float64)
	RotateAbout(angle, x, y float64)
}

// ParseColor parses a color name, hex string, or 3-4 numeric components.
func ParseColor(args ...any) (icolor.RGBA, *classfile.LineError) {
	rgba, ok := parse.Color(args...)
	if ok {
		return rgba, nil
	}
	if len(args) == 1 {
		if _, isStr := args[0].(string); isStr {
			return rgba, newInvalidParsErr(colorFlag, "invalid color name or hex color format")
		}
	}
	return rgba, newInvalidParsErr(colorFlag, invalidPars)
}

func newInvalidParsErr(flag, msg string) *classfile.LineError {
	return &classfile.LineError{Flag: flag, Msg: msg}
}
