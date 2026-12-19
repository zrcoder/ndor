package flow

import (
	"strings"
	"testing"

	flowlib "github.com/zrcoder/ndor/flow"
	"github.com/zrcoder/ndor/internal/app/assets"
)

// TestDocs checks the Flow wiki exists in both languages.
func TestDocs(t *testing.T) {
	load := assets.DocLoader("flow")
	for _, locale := range []string{"zh-Hans", "en"} {
		if load(locale) == "" {
			t.Errorf("flow docs: locale %q is empty", locale)
		}
	}
}

// TestPreview compiles the sample and checks the preview has a diagram.
func TestPreview(t *testing.T) {
	d, lineErr := flowlib.Compile(freeCode)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	if d == nil || d.Scene == nil {
		t.Fatalf("no scene: %v", d)
	}
	if svg := string(d.SVG()); !strings.Contains(svg, "<svg") {
		t.Fatalf("bad SVG: %.120q", svg)
	}
}
