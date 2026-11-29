package ndor

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

const (
	// drawFontFamily keeps Latin glyphs handwritten and falls back to Kaiti
	// for Chinese, which Shantell Sans does not cover.
	drawFontFamily    = `Shantell Sans, Virgil, "Kaiti SC", STKaiti, KaiTi, "Bradley Hand", "Segoe Print", "Comic Sans MS", cursive, system-ui, sans-serif`
	svgDrawFontFamily = `'Shantell Sans', Virgil, 'Kaiti SC', STKaiti, KaiTi, 'Bradley Hand', 'Segoe Print', 'Comic Sans MS', cursive, system-ui, sans-serif`
)

// drawFont is Shantell Sans, the handwriting font of the sketch style (SIL OFL, see fonts/OFL.txt).
//
//go:embed fonts/ShantellSans.ttf
var drawFont []byte

var registerDrawFont = sync.OnceFunc(func() {
	if err := ui.RegisterFont(drawFont, "Shantell Sans"); err != nil {
		panic(err)
	}
})
