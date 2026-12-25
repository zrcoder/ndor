// export by github.com/goplus/ixgo/cmd/qexp

package turtle

import (
	q "github.com/zrcoder/ndor/internal/core/api/turtle"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo"
)

func init() {
	ixgo.RegisterPackage(&ixgo.Package{
		Name: "turtle",
		Path: "turtle",
		Deps: map[string]string{
			"github.com/zrcoder/ndor/internal/core/classfile": "classfile",
			"github.com/zrcoder/ndor/internal/core/parse":     "parse",
			"github.com/zrcoder/ndor/internal/core/prelude":   "prelude",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"App": reflect.TypeFor[q.App](),
			"Cmd": reflect.TypeFor[q.Cmd](),
		},
		AliasTypes: map[string]reflect.Type{},
		Vars:       map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"XGot_App_Main": reflect.ValueOf(q.XGot_App_Main),
		},
		TypedConsts: map[string]ixgo.TypedConst{},
		UntypedConsts: map[string]ixgo.UntypedConst{
			"XGoPackage": {Typ: "untyped bool", Value: constant.MakeBool(bool(q.XGoPackage))},
		},
	})
}
