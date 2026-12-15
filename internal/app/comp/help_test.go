package comp

import (
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
)

func TestHelpOpensDoc(t *testing.T) {
	fsys := fstest.MapFS{
		"assets/wiki/Ndor.md":      &fstest.MapFile{Data: []byte("ndor doc")},
		"assets/wiki/Turtle.md":    &fstest.MapFile{Data: []byte("turtle doc")},
		"assets/wiki/Flow.md":      &fstest.MapFile{Data: []byte("flow doc")},
		"assets/wiki/en/Ndor.md":   &fstest.MapFile{Data: []byte("ndor doc")},
		"assets/wiki/en/Turtle.md": &fstest.MapFile{Data: []byte("turtle doc")},
		"assets/wiki/en/Flow.md":   &fstest.MapFile{Data: []byte("flow doc")},
	}
	h := NewHelp(HelpConfig{Module: "ndor", FS: fsys})

	tt := ui.NewTester(func() { h.View() }, 800, 700)
	tt.Frame()
	if tt.HasText("ndor doc") {
		t.Fatal("doc shows before Open")
	}

	h.Open()
	tt.Frame()
	if !tt.HasText("ndor doc") {
		t.Fatal("document does not show after Open")
	}
}
