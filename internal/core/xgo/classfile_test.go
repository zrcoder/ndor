package xgo_test

import (
	"strings"
	"testing"

	"github.com/goplus/reflectx"
	flowxgo "github.com/zrcoder/ndor/internal/core/flow/xgo"
	ndorxgo "github.com/zrcoder/ndor/internal/core/ndor/xgo"
	turtlexgo "github.com/zrcoder/ndor/internal/core/turtle/xgo"
)

// Guards the shared icall pool; bump icall1024 if headroom runs low.
func TestIcallCapacity(t *testing.T) {
	if _, err := ndorxgo.Run("//"); err != nil {
		t.Fatalf("ndor: %v", err)
	}
	if _, err := turtlexgo.Run("//"); err != nil {
		t.Fatalf("turtle: %v", err)
	}
	if _, err := flowxgo.Run("//"); err != nil {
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

// Keeps classfile.App host helpers unexported and invisible to XGo.
func TestHostHelpersHidden(t *testing.T) {
	runs := map[string]func(string) error{
		"ndor": func(code string) error {
			_, err := ndorxgo.Run(code)
			return err
		},
		"flow": func(code string) error {
			_, err := flowxgo.Run(code)
			return err
		},
		"turtle": func(code string) error {
			_, err := turtlexgo.Run(code)
			return err
		},
	}
	for _, name := range []string{"setContext", "setCmds", "setErr", "takeErr", "bind", "bound"} {
		for mod, run := range runs {
			if err := run(name + "(nil)"); err == nil {
				t.Errorf("%s: %s became callable from XGo code", mod, name)
			} else if !strings.Contains(err.Error(), "undefined: "+name) {
				t.Errorf("%s: %s: unexpected error: %v", mod, name, err)
			}
		}
	}
}
