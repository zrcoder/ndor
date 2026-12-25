package turtle

import (
	"github.com/zrcoder/ndor/internal/core/classfile"
	"github.com/zrcoder/ndor/internal/core/prelude"
)

const XGoPackage = true

type App struct {
	classfile.App
	prelude.Base
}

func XGot_App_Main(a classfile.Runner) { a.MainEntry() }

func (a *App) commandList() *[]Cmd { return classfile.Bound[*[]Cmd](a) }
