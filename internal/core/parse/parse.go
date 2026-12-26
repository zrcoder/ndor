// Package parse converts xgo arguments into colors and floats.
package parse

import (
	icolor "image/color"
	"math"
	"strconv"

	"golang.org/x/image/colornames"
)

// Color parses a color name, a hex string, or 3-4 numeric components.
func Color(args ...any) (icolor.RGBA, bool) {
	switch len(args) {
	case 1:
		s, ok := args[0].(string)
		if !ok {
			return icolor.RGBA{}, false
		}
		if c, ok := colornames.Map[s]; ok {
			return c, true
		}
		return hexColor(s)
	case 3, 4:
		var values [4]float64
		for i, arg := range args {
			f, ok := Float(arg)
			if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
				return icolor.RGBA{}, false
			}
			values[i] = f
		}
		if len(args) == 3 {
			values[3] = 0xff
		}
		return icolor.RGBA{
			R: clampByte(values[0]),
			G: clampByte(values[1]),
			B: clampByte(values[2]),
			A: clampByte(values[3]),
		}, true
	}
	return icolor.RGBA{}, false
}

// Float converts an xgo numeric argument to float64.
func Float(param any) (float64, bool) {
	switch v := param.(type) {
	case int:
		return float64(v), true
	case uint:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	}
	return 0, false
}

func hexColor(s string) (icolor.RGBA, bool) {
	if s == "" || s[0] != '#' {
		return icolor.RGBA{}, false
	}
	switch len(s) {
	case 7:
		v, err := strconv.ParseUint(s[1:], 16, 32)
		if err != nil {
			return icolor.RGBA{}, false
		}
		return icolor.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}, true
	case 4:
		v, err := strconv.ParseUint(s[1:], 16, 16)
		if err != nil {
			return icolor.RGBA{}, false
		}
		return icolor.RGBA{R: uint8(v>>8&0xf) * 17, G: uint8(v>>4&0xf) * 17, B: uint8(v&0xf) * 17, A: 0xff}, true
	}
	return icolor.RGBA{}, false
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v)
}
