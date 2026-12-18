package comp

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHelpOpensDoc(t *testing.T) {
	h := NewHelp(HelpConfig{Module: "ndor"})

	tt := ui.NewTester(func() { h.View() }, 800, 700)
	tt.Frame()
	if tt.HasText("Ndor") {
		t.Fatal("doc shows before Open")
	}

	h.Open()
	tt.Frame()
	if !tt.HasText("Ndor") {
		t.Fatal("document does not show after Open")
	}
}
