package flow

import (
	"os"
	"strings"
	"testing"

	"github.com/zrcoder/ndor/cmd/gui/internal/assets"
	flowlib "github.com/zrcoder/ndor/flow"
)

// TestDocs checks the Flow wiki has both tabs in both languages.
func TestDocs(t *testing.T) {
	load := assets.DocLoader(os.DirFS("../.."), "flow")
	for _, locale := range []string{"zh-Hans", "en"} {
		for tab := range 2 {
			if load(locale, tab) == "" {
				t.Errorf("flow docs: locale %q tab %d is empty", locale, tab)
			}
		}
	}
}

// TestPreview compiles the sample and checks the preview has a diagram and
// an animatable edge, as the canvas draws it.
func TestPreview(t *testing.T) {
	d, lineErr := flowlib.Compile(freeCode)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	if d == nil || len(d.Nodes) != 2 {
		t.Fatalf("got %v", d)
	}
	if !d.Animated {
		t.Fatal("edge is not animated")
	}
	if svg := string(d.SVG()); !strings.Contains(svg, "flow-animated") {
		t.Fatalf("SVG has no animation: %.120q", svg)
	}
}
