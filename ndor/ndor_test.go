package ndor

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/zrcoder/ndor/internal/core/xgo"
)

func TestCompile(t *testing.T) {
	type args struct {
		code string
	}
	tests := []struct {
		name string
		args args
		want *xgo.LineError
	}{
		{
			args: args{code: `color "unkown"`},
			want: &xgo.LineError{Number: 1, Msg: "invalid parameters"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got := Compile(tt.args.code)
			if got.Number != tt.want.Number {
				t.Errorf("Compile() got error number:%d, want:%d", got.Number, tt.want.Number)
			}
		})
	}

	_, lineErr := Compile(`color "red"
circle 0, 0, 10
fill
`)
	if lineErr != nil {
		t.Fatal(lineErr)
	}
	if _, lineErr := Compile("   "); lineErr == nil {
		t.Fatal("Compile(empty) succeeded, want an error")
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
	if svg := string(d.SVG(false)); !strings.Contains(svg, `stroke-width="3"`) {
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
	svg := string(d.SVG(false))
	if !strings.Contains(svg, `font-size="24"`) || !strings.Contains(svg, `font-size="13"`) {
		t.Fatalf("text sizes are not independent:\n%s", svg)
	}
}

func TestCompileConcurrent(t *testing.T) {
	const n = 12 // exceeds maxConcurrentRuns to exercise slot waiting
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			color := fmt.Sprintf("#%02x%02x%02x", i+1, i+2, i+3)
			d, lineErr := Compile(fmt.Sprintf("color %q\ntext %q, %d, 0\nfill", color, color, i*100))
			if lineErr != nil {
				t.Errorf("Compile(%d): %v", i, lineErr)
				return
			}
			svg := string(d.SVG(false))
			for j := range n {
				other := fmt.Sprintf("#%02x%02x%02x", j+1, j+2, j+3)
				if got := strings.Contains(svg, other); got != (j == i) {
					t.Errorf("drawing %d holds %q = %v", i, other, got)
				}
			}
		}(i)
	}
	wg.Wait()
}
