package flow

import (
	"maps"
	"slices"
	"testing"

	"github.com/zrcoder/ndor/internal/core/prelude"
)

func TestIconNamesMatchPrelude(t *testing.T) {
	got := slices.Sorted(maps.Keys(iconPaths))
	if !slices.Equal(got, prelude.FlowIconNames) {
		t.Fatalf("iconPaths and prelude.FlowIconNames diverged:\npaths:  %v\nprelude: %v", got, prelude.FlowIconNames)
	}
}
