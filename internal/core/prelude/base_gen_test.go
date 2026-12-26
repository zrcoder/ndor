package prelude

import (
	"reflect"
	"strings"
	"testing"

	"golang.org/x/image/colornames"
)

func TestBaseConstants(t *testing.T) {
	names := append([]string{"transparent", "up", "down"}, colornames.Names...)
	checkConstants(t, reflect.TypeFor[Base](), Base{}, names)
}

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
