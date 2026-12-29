// Package flow lays out flow diagrams built from model.Context.
package flow

import (
	"github.com/firede/limu"
	"github.com/firede/limu/diagram"
	"github.com/firede/limu/layout"
	"github.com/firede/limu/limumygo"
	model "github.com/zrcoder/ndor/internal/core/flow/model"
	"github.com/zrcoder/ndor/internal/font"
	"github.com/zrcoder/ndor/internal/sketch"
)

// Build measures, ranks and routes the collected diagram in the font it is drawn in, so that
// its labels take the room they need: in the sketch font when the diagram is drawn by
// hand, and in the system's font otherwise.
func Build(c *model.Context) (*Diagram, error) {
	d, err := limu.Parse(c.Mermaid(), diagram.Options{})
	if err != nil {
		return nil, err
	}
	fonts, bySketch := limumygo.DefaultFonts, sketch.On()
	if bySketch {
		fonts = limumygo.NewFonts(font.Sketch(), "monospace")
	}
	sc, err := d.Layout(&layout.Options{Measurer: fonts})
	if err != nil {
		return nil, err
	}
	return &Diagram{Scene: sc, Fonts: fonts}, nil
}
