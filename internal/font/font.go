// Package font holds the fonts the app draws its own text in.
package font

import (
	_ "embed"
	"encoding/base64"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// sketchName is the name the sketch font is registered under.
const sketchName = "Fuzzy Bubbles"

// kai are the names of the system's Kai faces, the handwritten Chinese faces, in the order
// they are tried: the Latin text is set in Fuzzy Bubbles, and the text it has no glyph for,
// the Chinese, in the first Kai face the system has.
var kai = []string{"Kaiti SC", "STKaiti", "KaiTi", "楷体", "AR PL UKai CN", "Noto Serif CJK SC"}

// sketchFont is the sketch font, Fuzzy Bubbles, under the SIL Open Font License:
// fonts/OFL.txt.
//
//go:embed fonts/FuzzyBubbles-Regular.ttf
var sketchFont []byte

// sketchOnce registers the sketch font, the first time it is asked for.
var sketchOnce = sync.OnceFunc(func() {
	_ = ui.RegisterFont(sketchFont, sketchName)
})

// Sketch is the family of the sketch font, which registers the font the first time it is
// asked for: Fuzzy Bubbles, then the system's Kai faces for the Chinese. A drawing in the
// sketch style reads as one in it, as a whiteboard's does. It is the system's font when the
// font cannot be registered.
func Sketch() string {
	sketchOnce()
	return strings.Join(append([]string{sketchName}, kai...), ", ")
}

// sketchCSS is the document style that carries the sketch font itself, so that an exported
// SVG shows it on a machine that does not have it.
var sketchCSS = sync.OnceValue(func() string {
	return `<style>@font-face{font-family:"` + sketchName + `";src:url(data:font/ttf;base64,` +
		base64.StdEncoding.EncodeToString(sketchFont) + `) format("truetype")}</style>`
})

// SketchCSS is the markup of the style that embeds the sketch font, for an SVG document that
// is drawn in it.
func SketchCSS() string { return sketchCSS() }
