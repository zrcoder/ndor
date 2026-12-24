package parse

import (
	icolor "image/color"
	"math"
	"testing"
)

func TestColorNumericClamp(t *testing.T) {
	cases := []struct {
		name string
		args []any
		want icolor.RGBA
		ok   bool
	}{
		{"normal", []any{1, 2, 3}, icolor.RGBA{1, 2, 3, 0xff}, true},
		{"alpha", []any{1, 2, 3, 4}, icolor.RGBA{1, 2, 3, 4}, true},
		{"clamp", []any{300, -1, 12.9, 1000}, icolor.RGBA{255, 0, 12, 255}, true},
		{"nan", []any{math.NaN(), 0, 0}, icolor.RGBA{}, false},
		{"inf", []any{0, math.Inf(1), 0}, icolor.RGBA{}, false},
		{"negInf", []any{0, 0, 0, math.Inf(-1)}, icolor.RGBA{}, false},
		{"string", []any{"red", 0, 0}, icolor.RGBA{}, false},
	}
	for _, tc := range cases {
		got, ok := Color(tc.args...)
		if ok != tc.ok || got != tc.want {
			t.Errorf("%s: Color(%v) = (%v, %v), want (%v, %v)", tc.name, tc.args, got, ok, tc.want, tc.ok)
		}
	}
}
