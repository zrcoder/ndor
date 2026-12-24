package ndor

import (
	ndorlib "github.com/zrcoder/ndor/internal/core/ndor"
	"github.com/zrcoder/ndor/internal/core/prelude"
	"github.com/zrcoder/ndor/internal/core/xgoerr"
)

const XGoPackage = true

const Preserve = "preserve"

type App struct {
	xgoerr.App
	prelude.Base
	Ctx *ndorlib.Context
}

func XGot_App_Main(a xgoerr.Runner) { a.MainEntry() }

func (a *App) SetContext(c *ndorlib.Context) { a.Ctx = c }

func (a *App) Color(args ...any) {
	rgba, err := ndorlib.ParseColor(args...)
	if err != nil {
		a.SetErr(err)
		return
	}
	a.Ctx.SetRGBA255(int(rgba.R), int(rgba.G), int(rgba.B), int(rgba.A))
}

func (a *App) Rectangle(x, y, w, h float64, r ...float64) {
	if len(r) == 0 {
		a.Ctx.DrawRectangle(x, y, w, h)
	} else {
		a.Ctx.DrawRoundedRectangle(x, y, w, h, r[0])
	}
}

func (a *App) Circle(x, y, r float64) {
	a.Ctx.DrawCircle(x, y, r)
}

func (a *App) Clip() {
	a.Ctx.Clip()
}

func (a *App) Ellipse(x, y, rx, ry float64) {
	a.Ctx.DrawEllipse(x, y, rx, ry)
}

func (a *App) From(x, y float64) {
	a.Ctx.MoveTo(x, y)
}

func (a *App) To(x, y float64) {
	a.Ctx.LineTo(x, y)
}

func (a *App) Dash(args ...float64) {
	a.Ctx.SetDash(args...)
}

func (a *App) LineWidth(width float64) {
	a.Ctx.SetLineWidth(width)
}

func (a *App) Text(s string, x, y float64, textSize ...float64) {
	a.Ctx.DrawString(s, x, y, textSize...)
}

func (a *App) Arc(x, y, r, angle1, angle2 float64) {
	angle1 = ndorlib.Radians(angle1)
	angle2 = ndorlib.Radians(angle2)
	a.Ctx.DrawArc(x, y, r, angle1, angle2)
}

func (a *App) EllipseArc(x, y, rx, ry, angle1, angle2 float64) {
	angle1 = ndorlib.Radians(angle1)
	angle2 = ndorlib.Radians(angle2)
	a.Ctx.DrawEllipticalArc(x, y, rx, ry, angle1, angle2)
}

func (a *App) Polygon(n int, x, y, r float64, degree ...float64) {
	deg := 0.0
	if len(degree) > 0 {
		deg = degree[0]
	}
	a.Ctx.DrawRegularPolygon(n, x, y, r, ndorlib.Radians(deg))
}

func (a *App) Translate(x, y float64) {
	a.Ctx.Translate(x, y)
}

func (a *App) Scale(x, y float64) {
	a.Ctx.Scale(x, y)
}

func (a *App) Rotate(x, y, angle float64) {
	a.Ctx.RotateAbout(ndorlib.Radians(angle), x, y)
}

func (a *App) Bezier(x1, y1, x2, y2 float64, p ...float64) {
	if len(p) == 2 {
		a.Ctx.CubicTo(x1, y1, x2, y2, p[0], p[1])
	} else {
		a.Ctx.QuadraticTo(x1, y1, x2, y2)
	}
}

func (a *App) Fill(mode ...string) {
	if len(mode) == 1 && mode[0] == Preserve {
		a.Ctx.FillPreserve()
	} else {
		a.Ctx.Fill()
	}
}

func (a *App) Stroke(mode ...string) {
	if len(mode) == 1 && mode[0] == Preserve {
		a.Ctx.StrokePreserve()
	} else {
		a.Ctx.Stroke()
	}
}

func (a *App) Clear() {
	a.Ctx.Clear()
}

func (a *App) Push() {
	a.Ctx.Push()
}

func (a *App) Pop() {
	a.Ctx.Pop()
}
