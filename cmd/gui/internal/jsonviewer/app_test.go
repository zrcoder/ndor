package jsonviewer

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestViewShowsJSONTreeAndParseError(t *testing.T) {
	a := New()
	tt := ui.NewTester(func(c *ui.Context) { a.View(c) }, 900, 600)
	if !tt.HasText("name") || tt.HasText(`"name"`) {
		t.Fatalf("key should be unquoted: %q", tt.Texts())
	}
	if !tt.HasText(`"Ada & Grace"`) || !tt.HasText("true") {
		t.Fatalf("typed values missing: %q", tt.Texts())
	}

	a.editor.Buffer.Set(`{`)
	tt.Frame()
	if !tt.HasText("Invalid JSON") {
		t.Fatalf("parse error missing: %q", tt.Texts())
	}
}
