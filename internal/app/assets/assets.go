// Package assets loads the images, icons and wiki pages used by the GUI.
package assets

import (
	"bytes"
	"image"
	"image/png"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

func read(fsys fs.FS, name string) []byte {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		panic(err)
	}
	return data
}

// Bitmap decodes an embedded PNG from the assets directory.
func Bitmap(fsys fs.FS, name string) *ui.Bitmap {
	b, err := ui.DecodeBitmap(read(fsys, "assets/"+name))
	if err != nil {
		panic(err)
	}
	return b
}

// SpriteSheet decodes a horizontal sprite sheet into per-frame bitmaps.
func SpriteSheet(fsys fs.FS, name string, frames, size int) []*ui.Bitmap {
	img, err := png.Decode(bytes.NewReader(read(fsys, "assets/"+name)))
	if err != nil {
		panic(err)
	}
	b := img.Bounds()
	fw := b.Dx() / frames
	out := make([]*ui.Bitmap, frames)
	for i := range out {
		frame := image.NewRGBA(image.Rect(0, 0, size, size))
		src := image.Rect(b.Min.X+i*fw, b.Min.Y, b.Min.X+(i+1)*fw, b.Max.Y)
		draw.CatmullRom.Scale(frame, frame.Bounds(), img, src, draw.Over, nil)
		out[i] = ui.NewBitmap(frame)
	}
	return out
}

// DocLoader returns a wiki loader for a module: Chinese reads its page,
// every other language en/.
func DocLoader(fsys fs.FS, module string) func(locale string) string {
	name := ""
	if module != "" {
		name = strings.ToUpper(module[:1]) + module[1:] + ".md"
	}
	return func(locale string) string {
		if name == "" {
			return ""
		}
		path := "assets/wiki/" + name
		if !strings.HasPrefix(locale, "zh") {
			path = "assets/wiki/en/" + name
		}
		data, _ := fs.ReadFile(fsys, path)
		return string(data)
	}
}
