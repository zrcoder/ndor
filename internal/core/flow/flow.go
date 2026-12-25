// Package flow lays out flow diagrams built from model.Context.
package flow

import (
	"github.com/firede/limu"
	"github.com/firede/limu/diagram"
	"github.com/firede/limu/layout"
	"github.com/firede/limu/limumygo"
	model "github.com/zrcoder/ndor/internal/core/flow/model"
)

// Build measures, ranks and routes the collected diagram.
func Build(c *model.Context) (*Diagram, error) {
	d, err := limu.Parse(c.Mermaid(), diagram.Options{})
	if err != nil {
		return nil, err
	}
	sc, err := d.Layout(&layout.Options{Measurer: limumygo.DefaultFonts})
	if err != nil {
		return nil, err
	}
	return &Diagram{Scene: sc}, nil
}
