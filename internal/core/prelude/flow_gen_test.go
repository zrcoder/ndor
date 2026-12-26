package prelude

import (
	"reflect"
	"slices"
	"testing"
)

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
