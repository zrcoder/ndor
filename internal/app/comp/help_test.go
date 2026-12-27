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

	if err := tt.Click("GitHub"); err != nil {
		t.Fatal(err)
	}
	if got := tt.OpenedURLs(); len(got) != 1 || got[0] != "https://github.com/zrcoder/ndor" {
		t.Fatalf("opened URLs = %v", got)
	}
}
