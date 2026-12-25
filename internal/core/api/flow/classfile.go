package flow

import (
	"github.com/zrcoder/ndor/internal/core/classfile"
	model "github.com/zrcoder/ndor/internal/core/flow/model"
	"github.com/zrcoder/ndor/internal/core/prelude"
)

const XGoPackage = true

type App struct {
	classfile.App
	prelude.Base
	prelude.FlowBase
}

func XGot_App_Main(a classfile.Runner) { a.MainEntry() }

func (a *App) context() *model.Context { return classfile.Bound[*model.Context](a) }
