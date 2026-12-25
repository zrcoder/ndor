package ndor

import (
	"github.com/zrcoder/ndor/internal/core/classfile"
	"github.com/zrcoder/ndor/internal/core/draw"
	"github.com/zrcoder/ndor/internal/core/prelude"
)

const XGoPackage = true

type App struct {
	classfile.App
	prelude.Base
}

func XGot_App_Main(a classfile.Runner) { a.MainEntry() }

func (a *App) context() draw.Context { return classfile.Bound[draw.Context](a) }
