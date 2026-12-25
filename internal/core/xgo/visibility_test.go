package xgo_test

import (
	"strings"
	"testing"

	flowxgo "github.com/zrcoder/ndor/internal/core/flow/xgo"
	ndorxgo "github.com/zrcoder/ndor/internal/core/ndor/xgo"
	turtlexgo "github.com/zrcoder/ndor/internal/core/turtle/xgo"
)

// TestHostHelpersHidden keeps the Go-side App wiring out of the XGo language.
// Host state and errors are injected through unexported methods on classfile.App;
// if any of them become exported, they show up as user-callable functions and
// in completions (setContext(nil) even crashes the current run).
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
