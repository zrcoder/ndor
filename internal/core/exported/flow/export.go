// export by github.com/goplus/ixgo/cmd/qexp

package flow

import (
	q "github.com/zrcoder/ndor/internal/core/api/flow"

	"reflect"

	"github.com/goplus/ixgo"
)

func init() {
	ixgo.RegisterPackage(&ixgo.Package{
		Name: "flow",
		Path: "flow",
		Deps: map[string]string{
			"github.com/zrcoder/ndor/internal/core/flow": "flow",
		},
		Interfaces: map[string]reflect.Type{},
		NamedTypes: map[string]reflect.Type{},
		AliasTypes: map[string]reflect.Type{
			"Node":  reflect.TypeFor[q.Node](),
			"Style": reflect.TypeFor[q.Style](),
		},
		Vars: map[string]reflect.Value{},
		Funcs: map[string]reflect.Value{
			"Activate":   reflect.ValueOf(q.Activate),
			"Alt":        reflect.ValueOf(q.Alt),
			"And":        reflect.ValueOf(q.And),
			"Autonumber": reflect.ValueOf(q.Autonumber),
			"Box":        reflect.ValueOf(q.Box),
			"Break":      reflect.ValueOf(q.Break),
			"Create":     reflect.ValueOf(q.Create),
			"Critical":   reflect.ValueOf(q.Critical),
			"Deactivate": reflect.ValueOf(q.Deactivate),
			"Destroy":    reflect.ValueOf(q.Destroy),
			"Direction":  reflect.ValueOf(q.Direction),
			"Else":       reflect.ValueOf(q.Else),
			"End":        reflect.ValueOf(q.End),
			"Link":       reflect.ValueOf(q.Link),
			"Loop":       reflect.ValueOf(q.Loop),
			"NewNode":    reflect.ValueOf(q.NewNode),
			"NewStyle":   reflect.ValueOf(q.NewStyle),
			"Note":       reflect.ValueOf(q.Note),
			"Opt":        reflect.ValueOf(q.Opt),
			"Option":     reflect.ValueOf(q.Option),
			"Par":        reflect.ValueOf(q.Par),
			"Sequence":   reflect.ValueOf(q.Sequence),
		},
		TypedConsts:   map[string]ixgo.TypedConst{},
		UntypedConsts: map[string]ixgo.UntypedConst{},
	})
}
