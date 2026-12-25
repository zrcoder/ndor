// Package xgo interprets ndor XGo code.
package xgo

import (
	"github.com/zrcoder/ndor/internal/core/classfile"
	"github.com/zrcoder/ndor/internal/core/ndor"
	corexgo "github.com/zrcoder/ndor/internal/core/xgo"

	_ "github.com/goplus/ixgo/pkg/math"
	_ "github.com/goplus/ixgo/pkg/math/rand"
	_ "github.com/zrcoder/ndor/internal/core/exported/ndor"
)

const (
	ext     = "_ndor.gox"
	appPath = "github.com/zrcoder/ndor/internal/core/api/ndor"
)

// "preserve" enables `fill preserve`; Preserve keeps the capitalized spelling.
func init() { corexgo.RegisterClass(ext, "ndor", appPath, "preserve") }

func Run(code string) (*ndor.Context, *corexgo.LineError) {
	c := ndor.NewContext()
	err := corexgo.Run(ext, appPath, code, func(a corexgo.Runner) {
		classfile.Bind(a, c)
	})
	if err != nil && err.Flag != "" {
		err.Number = corexgo.FindLine(code, err.Flag)
	}
	return c, err
}
