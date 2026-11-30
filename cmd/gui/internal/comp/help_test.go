package comp

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHelpShowsAfterOpen(t *testing.T) {
	h := NewHelp(HelpConfig{
		ExampleNames: []string{"one"},
		Examples:     map[string]string{"one": "code"},
		LoadDoc:      func(string, int) string { return "doc" },
	})

	tt := ui.NewTester(func(c *ui.Context) { h.View(c) }, 400, 300)
	if tt.HasText("Examples") {
		t.Fatal("help shows before Open")
	}

	h.Open()
	tt.Frame()
	if !tt.HasText("Examples") || !tt.HasText("Document") {
		t.Fatal("help dialog does not show after Open")
	}
}

func TestHelpOpenOverride(t *testing.T) {
	called := false
	h := NewHelp(HelpConfig{OnOpen: func() { called = true }})
	tt := ui.NewTester(func(c *ui.Context) { h.View(c) }, 400, 300)

	h.Open()
	tt.Frame()
	if !called {
		t.Fatal("OnOpen not called")
	}
	if tt.HasText("Examples") {
		t.Fatal("default help dialog still shows")
	}
}

func TestHelpExamplesOverlay(t *testing.T) {
	picked := ""
	h := NewHelp(HelpConfig{
		ExampleNames:  []string{"one"},
		Examples:      map[string]string{"one": "code"},
		OnPickExample: func(code string) { picked = code },
		LoadDoc:       func(string, int) string { return "doc" },
	})
	tt := ui.NewTester(func(c *ui.Context) { h.View(c) }, 400, 300)
	h.Open()
	tt.Frame()
	if err := tt.Click("Examples"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("one"); err != nil {
		t.Fatal(err)
	}
	if picked != "code" {
		t.Fatalf("picked %q", picked)
	}
	if h.showExamples {
		t.Fatal("examples overlay stayed open")
	}
}
