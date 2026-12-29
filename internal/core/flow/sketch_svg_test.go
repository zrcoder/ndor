package flow

import (
	"strings"
	"testing"

	model "github.com/zrcoder/ndor/internal/core/flow/model"
	"github.com/zrcoder/ndor/internal/sketch"
)

func TestSketchSVGEmbedsFont(t *testing.T) {
	sketch.Set(true)
	defer sketch.Set(false)
	c := &model.Context{}
	c.NewNode("A")
	d, err := Build(c)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(d.SVG(sketch.On()))
	if !strings.Contains(svg, "Fuzzy Bubbles") {
		t.Fatalf("missing sketch font in SVG:\n%s", svg)
	}
}

func TestSketchSVGEdgeOpacity(t *testing.T) {
	sketch.Set(true)
	defer sketch.Set(false)
	c := &model.Context{}
	a := c.NewNode("A")
	b := c.NewNode("B")
	c.Link(a, b, "hi").Opacity(0.5)
	d, err := Build(c)
	if err != nil {
		t.Fatal(err)
	}
	svg := string(d.SVG(sketch.On()))
	if !strings.Contains(svg, `opacity="0.5"`) {
		t.Fatalf("missing opacity in sketch SVG:\n%s", svg)
	}
}
