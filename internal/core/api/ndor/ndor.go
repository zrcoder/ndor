package ndor

import (
	"github.com/zrcoder/ndor/internal/core/classfile"
	"github.com/zrcoder/ndor/internal/core/draw"
)

const preserve = "preserve"

// Preserve lets XGo code pass the unquoted constant `preserve`.
func (*App) Preserve() string { return preserve }

func (a *App) Color(args ...any) {
	rgba, err := draw.ParseColor(args...)
	if err != nil {
		classfile.SetErr(a, err)
		return
	}
	a.context().SetRGBA255(int(rgba.R), int(rgba.G), int(rgba.B), int(rgba.A))
}

func (a *App) Rectangle(x, y, w, h float64, r ...float64) {
	if len(r) == 0 {
		a.context().DrawRectangle(x, y, w, h)
	} else {
		a.context().DrawRoundedRectangle(x, y, w, h, r[0])
	}
}

func (a *App) Circle(x, y, r float64) {
	a.context().DrawCircle(x, y, r)
}

func (a *App) Clip() {
	a.context().Clip()
}

func (a *App) Ellipse(x, y, rx, ry float64) {
	a.context().DrawEllipse(x, y, rx, ry)
}

func (a *App) From(x, y float64) {
	a.context().MoveTo(x, y)
}

func (a *App) To(x, y float64) {
	a.context().LineTo(x, y)
}

func (a *App) Dash(args ...float64) {
	a.context().SetDash(args...)
}

func (a *App) LineWidth(width float64) {
	a.context().SetLineWidth(width)
}

func (a *App) Text(s string, x, y float64, textSize ...float64) {
	a.context().DrawString(s, x, y, textSize...)
}

func (a *App) Arc(x, y, r, angle1, angle2 float64) {
	angle1 = draw.Radians(angle1)
	angle2 = draw.Radians(angle2)
	a.context().DrawArc(x, y, r, angle1, angle2)
}

func (a *App) EllipseArc(x, y, rx, ry, angle1, angle2 float64) {
	angle1 = draw.Radians(angle1)
	angle2 = draw.Radians(angle2)
	a.context().DrawEllipticalArc(x, y, rx, ry, angle1, angle2)
}

func (a *App) Polygon(n int, x, y, r float64, degree ...float64) {
	deg := 0.0
	if len(degree) > 0 {
		deg = degree[0]
	}
	a.context().DrawRegularPolygon(n, x, y, r, draw.Radians(deg))
}

func (a *App) Translate(x, y float64) {
	a.context().Translate(x, y)
}

func (a *App) Scale(x, y float64) {
	a.context().Scale(x, y)
}

func (a *App) Rotate(x, y, angle float64) {
	a.context().RotateAbout(draw.Radians(angle), x, y)
}

func (a *App) Bezier(x1, y1, x2, y2 float64, p ...float64) {
	if len(p) == 2 {
		a.context().CubicTo(x1, y1, x2, y2, p[0], p[1])
	} else {
		a.context().QuadraticTo(x1, y1, x2, y2)
	}
}

func (a *App) Fill(mode ...string) {
	if len(mode) == 1 && mode[0] == preserve {
		a.context().FillPreserve()
	} else {
		a.context().Fill()
	}
}

func (a *App) Stroke(mode ...string) {
	if len(mode) == 1 && mode[0] == preserve {
		a.context().StrokePreserve()
	} else {
		a.context().Stroke()
	}
}

func (a *App) Clear() {
	a.context().Clear()
}

func (a *App) Push() {
	a.context().Push()
}

func (a *App) Pop() {
	a.context().Pop()
}
