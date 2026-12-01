package comp

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHelpOpensDoc(t *testing.T) {
	h := NewHelp(HelpConfig{
		LoadDoc: func(string, int) string { return "doc" },
	})

	tt := ui.NewTester(func(c *ui.Context) { h.View(c) }, 400, 300)
	if tt.HasText("doc") {
		t.Fatal("doc shows before Open")
	}

	h.Open()
	tt.Frame()
	if !tt.HasText("doc") {
		t.Fatal("document does not show after Open")
	}
}
