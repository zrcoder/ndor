// export by github.com/goplus/ixgo/cmd/qexp

package flow

import (
	q "github.com/zrcoder/ndor/api/flow"

	"reflect"

	"github.com/goplus/ixgo"
)

func init() {
	ixgo.RegisterPackage(&ixgo.Package{
		Name: "flow",
		Path: "github.com/zrcoder/ndor/api/flow",
		Deps: map[string]string{
			"github.com/zrcoder/ndor/internal/core/flow": "flow",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{},
		AliasTypes: map[string]reflect.Type{},
		Vars:       map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"Connect":   reflect.ValueOf(q.Connect),
			"Direction": reflect.ValueOf(q.Direction),
			"Node":      reflect.ValueOf(q.Node),
		},
		TypedConsts:   map[string]ixgo.TypedConst{},
		UntypedConsts: map[string]ixgo.UntypedConst{},
	})
}
