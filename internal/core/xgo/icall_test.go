package xgo_test

import (
	"testing"

	"github.com/goplus/reflectx"
	flowxgo "github.com/zrcoder/ndor/internal/core/flow/xgo"
	ndorxgo "github.com/zrcoder/ndor/internal/core/ndor/xgo"
	turtlexgo "github.com/zrcoder/ndor/internal/core/turtle/xgo"
)

// Guards the shared icall pool; bump icall1024 if headroom runs low.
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
