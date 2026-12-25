// export by github.com/goplus/ixgo/cmd/qexp

package ndor

import (
	q "github.com/zrcoder/ndor/internal/core/api/ndor"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo"
)

func init() {
	ixgo.RegisterPackage(&ixgo.Package{
		Name: "ndor",
		Path: "ndor",
		Deps: map[string]string{
			"github.com/zrcoder/ndor/internal/core/classfile": "classfile",
			"github.com/zrcoder/ndor/internal/core/draw":      "draw",
			"github.com/zrcoder/ndor/internal/core/prelude":   "prelude",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"App": reflect.TypeFor[q.App](),
		},
		AliasTypes: map[string]reflect.Type{},
		Vars:       map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"XGot_App_Main": reflect.ValueOf(q.XGot_App_Main),
		},
		TypedConsts: map[string]ixgo.TypedConst{},
		UntypedConsts: map[string]ixgo.UntypedConst{
			"Preserve":   {Typ: "untyped string", Value: constant.MakeString(string(q.Preserve))},
			"XGoPackage": {Typ: "untyped bool", Value: constant.MakeBool(bool(q.XGoPackage))},
		},
	})
}
