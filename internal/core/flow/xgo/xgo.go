// Package xgo interprets flow XGo code.
package xgo

import (
	"github.com/zrcoder/ndor/internal/core/classfile"
	model "github.com/zrcoder/ndor/internal/core/flow/model"
	corexgo "github.com/zrcoder/ndor/internal/core/xgo"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/zrcoder/ndor/internal/core/exported/flow"
)

const (
	ext     = "_flow.gox"
	appPath = "github.com/zrcoder/ndor/internal/core/api/flow"
)

func init() { corexgo.RegisterClass(ext, "flow", appPath) }

func Run(code string) (*model.Context, *corexgo.LineError) {
	c := &model.Context{}
	err := corexgo.Run(ext, appPath, code, func(a corexgo.Runner) {
		classfile.Bind(a, c)
	})
	return c, err
}
