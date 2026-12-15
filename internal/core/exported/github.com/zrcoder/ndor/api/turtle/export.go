// export by github.com/goplus/ixgo/cmd/qexp

package turtle

import (
	q "github.com/zrcoder/ndor/api/turtle"

	"reflect"

	"github.com/goplus/ixgo"
)

func init() {
	ixgo.RegisterPackage(&ixgo.Package{
		Name: "turtle",
		Path: "github.com/zrcoder/ndor/api/turtle",
		Deps: map[string]string{
			"github.com/zrcoder/ndor/internal/core/parse":  "parse",
			"github.com/zrcoder/ndor/internal/core/xgoerr": "xgoerr",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{},
		AliasTypes: map[string]reflect.Type{},
		Vars: map[string]reflect.Value{
			"CmdQueue": reflect.ValueOf(&q.CmdQueue),
		},
		Funcs: map[string]reflect.Value{
			"Clear": reflect.ValueOf(q.Clear),
			"Color": reflect.ValueOf(q.Color),
			"Home":  reflect.ValueOf(q.Home),
			"Left":  reflect.ValueOf(q.Left),
			"Pen":   reflect.ValueOf(q.Pen),
			"Right": reflect.ValueOf(q.Right),
			"Step":  reflect.ValueOf(q.Step),
			"Width": reflect.ValueOf(q.Width),
		},
		TypedConsts:   map[string]ixgo.TypedConst{},
		UntypedConsts: map[string]ixgo.UntypedConst{},
	})
}
