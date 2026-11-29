package ndor

import (
	"strings"
	"testing"

	"github.com/zrcoder/ndor/internal/xgoerr"
)

func TestRun(t *testing.T) {
	type args struct {
		code string
	}
	tests := []struct {
		name string
		args args
		want *xgoerr.LineError
	}{
		{
			args: args{code: `color "unkown"`},
			want: &xgoerr.LineError{Number: 1, Msg: "invalid parameters"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got := Run(tt.args.code)
			if got.Number != tt.want.Number {
				t.Errorf("Run() got error number:%d, want:%d", got.Number, tt.want.Number)
			}
		})
	}

	uri, lineErr := Run(`color "red"
circle 0, 0, 10
fill
`)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	if !strings.HasPrefix(uri, "data:image/svg+xml;base64,") {
		t.Fatalf("Run() = %q", uri)
	}
	if _, lineErr := Compile("   "); lineErr == nil {
		t.Fatal("Compile(empty) succeeded, want an error")
	}
}

func TestSetHanddrawn(t *testing.T) {
	t.Cleanup(func() { SetHanddrawn(false) })
	code := `color "black"
rectangle -100, -60, 200, 120
stroke`
	SetHanddrawn(false)
	plain, lineErr := Compile(code)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	SetHanddrawn(true)
	sketch, lineErr := Compile(code)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	if string(plain.SVG()) == string(sketch.SVG()) {
		t.Fatal("SetHanddrawn(true) did not change the drawing")
	}
}

func TestLineWidthAndEllipseArc(t *testing.T) {
	const code = `color "black"
lineWidth 3
ellipseArc 0, 0, 40, 15, 0, 150
stroke`
	d, lineErr := Compile(code)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	if svg := string(d.SVG()); !strings.Contains(svg, `stroke-width="3"`) {
		t.Fatalf("lineWidth was not applied:\n%s", svg)
	}
}

func TestTextSize(t *testing.T) {
	const code = `color "black"
text "big", 0, 0, 24
text "small", 0, 40`
	d, lineErr := Compile(code)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	svg := string(d.SVG())
	if !strings.Contains(svg, `font-size="24"`) || !strings.Contains(svg, `font-size="13"`) {
		t.Fatalf("text sizes are not independent:\n%s", svg)
	}
}
