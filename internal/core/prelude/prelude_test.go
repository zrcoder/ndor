package prelude

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"golang.org/x/image/colornames"
)

func checkConstants(t *testing.T, typ reflect.Type, recv any, names []string) {
	t.Helper()
	for _, name := range names {
		method := strings.ToUpper(name[:1]) + name[1:]
		m, ok := typ.MethodByName(method)
		if !ok {
			t.Errorf("%v is missing %s for %q; run go generate ./...", typ, method, name)
			continue
		}
		if got := m.Func.Call([]reflect.Value{reflect.ValueOf(recv)})[0].String(); got != name {
			t.Errorf("%v.%s() = %q, want %q", typ, method, got, name)
		}
	}
}

func TestBaseConstants(t *testing.T) {
	names := append([]string{"transparent", "up", "down"}, colornames.Names...)
	checkConstants(t, reflect.TypeFor[Base](), Base{}, names)
}

func TestFlowIconConstants(t *testing.T) {
	if !slices.IsSorted(FlowIconNames) || !slices.IsSorted(FlowIconConstants) {
		t.Fatal("icon lists must stay sorted")
	}
	for _, name := range FlowIconConstants {
		if !slices.Contains(FlowIconNames, name) {
			t.Errorf("FlowIconConstants contains unknown icon %q", name)
		}
	}
	checkConstants(t, reflect.TypeFor[FlowBase](), FlowBase{}, FlowIconConstants)
}
