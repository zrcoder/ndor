// Package assets loads the images, icons and wiki pages used by the GUI.
package assets

import (
	"bytes"
	"embed"
	"encoding/json/v2"
	"image"
	"image/png"
	"io/fs"
	"strings"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

//go:embed *.png svg wiki practice
var FS embed.FS

// ReadFile returns an embedded file as a string.
func ReadFile(name string) (string, error) {
	data, err := fs.ReadFile(FS, name)
	return string(data), err
}

// DecodeJSON unmarshals an embedded JSON file into v.
func DecodeJSON(name string, v any) error {
	data, err := fs.ReadFile(FS, name)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// Bitmap decodes an embedded PNG.
func Bitmap(name string) *ui.Bitmap {
	b, err := ui.DecodeBitmap(read(name))
	if err != nil {
		panic(err)
	}
	return b
}

// SpriteSheet decodes a horizontal sprite sheet into per-frame bitmaps.
func SpriteSheet(name string, frames, size int) []*ui.Bitmap {
	img, err := png.Decode(bytes.NewReader(read(name)))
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
func DocLoader(module string) func(locale string) string {
	name := ""
	if module != "" {
		name = strings.ToUpper(module[:1]) + module[1:] + ".md"
	}
	return func(locale string) string {
		if name == "" {
			return ""
		}
		path := "wiki/" + name
		if !strings.HasPrefix(locale, "zh") {
			path = "wiki/en/" + name
		}
		data, _ := fs.ReadFile(FS, path)
		return string(data)
	}
}

func read(name string) []byte {
	data, err := fs.ReadFile(FS, name)
	if err != nil {
		panic(err)
	}
	return data
}
