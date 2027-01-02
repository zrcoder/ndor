// export by github.com/goplus/ixgo/cmd/qexp

package flow

import (
	q "github.com/zrcoder/ndor/internal/core/api/flow"

	"go/constant"
	"reflect"

	"github.com/goplus/ixgo/reg"
)

func init() {
	reg.RegisterPackage(&reg.Package{
		Name:     "flow",
		Path:     "flow",
		HostPath: "github.com/zrcoder/ndor/internal/core/api/flow",
		Deps: map[string]string{
			"github.com/zrcoder/ndor/internal/core/classfile":  "classfile",
			"github.com/zrcoder/ndor/internal/core/flow/model": "model",
			"github.com/zrcoder/ndor/internal/core/prelude":    "prelude",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{
			"App": reflect.TypeFor[q.App](),
		},
		AliasTypes: map[string]reflect.Type{
			"Edge":  reflect.TypeFor[q.Edge](),
			"Node":  reflect.TypeFor[q.Node](),
			"Style": reflect.TypeFor[q.Style](),
		},
		Vars: map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"XGot_App_Main": reflect.ValueOf(q.XGot_App_Main),
		},
		TypedConsts: map[string]reg.TypedConst{},
		UntypedConsts: map[string]reg.UntypedConst{
			"XGoPackage": {Typ: "untyped bool", Value: constant.MakeBool(bool(q.XGoPackage))},
		},
	})
}
