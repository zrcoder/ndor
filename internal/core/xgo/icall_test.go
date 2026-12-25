package xgo_test

import (
	"testing"

	"github.com/goplus/reflectx"
	flowxgo "github.com/zrcoder/ndor/internal/core/flow/xgo"
	ndorxgo "github.com/zrcoder/ndor/internal/core/ndor/xgo"
	turtlexgo "github.com/zrcoder/ndor/internal/core/turtle/xgo"
)

// TestIcallCapacity guards the reflectx icall pool shared by the three
// classfile Apps. Each classfile's first compile binds its whole App method
// table, and the slots add up; if the shared pool runs out ixgo calls
// log.Fatalf and the app exits. Keep 2x headroom over current usage and bump
// the icall import in classfile.go (e.g. icall1024 -> icall2048) when this fails.
func TestIcallCapacity(t *testing.T) {
	if _, err := ndorxgo.Run(""); err != nil {
		t.Fatalf("ndor: %v", err)
	}
	if _, err := turtlexgo.Run(""); err != nil {
		t.Fatalf("turtle: %v", err)
	}
	if _, err := flowxgo.Run(""); err != nil {
		t.Fatalf("flow: %v", err)
	}

	cap, used, avail := reflectx.IcallStat()
	t.Logf("icall cap=%d used=%d avail=%d", cap, used, avail)
	if used == 0 {
		t.Fatal("no icall slots bound; test did not exercise the runtime")
	}
	if used*2 > cap {
		t.Fatalf("icall headroom too low: used %d of %d; bump the icall import in classfile.go", used, cap)
	}
}
