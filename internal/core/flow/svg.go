package flow

import limusvg "github.com/firede/limu/svg"

// SVG returns the diagram as a standalone SVG document.
func (d *Diagram) SVG() []byte {
	if d == nil || d.Scene == nil {
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	}
	return []byte(limusvg.Render(d.Scene, nil))
}
