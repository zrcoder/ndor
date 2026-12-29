package xgo

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"

	corexgo "github.com/zrcoder/ndor/internal/core/xgo"
)

func TestRun(t *testing.T) {
	codes := []string{
		`color "black"`,
		`color`,
		`Color`,
		`Color "lightgreen"
Circle 0, 0, 300
Fill`,
		`color "lightgreen"
circle 0, 0, 300
fill`,
		`color "notExistColorName"`,
	}
	for i, code := range codes {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			_, err := Run(code)
			switch i {
			case 1, 2:
				if err == nil || err.Flag != "color" || err.Msg != "invalid parameters" {
					t.Fatalf("code %d: got %v", i, err)
				}
			case 5:
				if err == nil || err.Flag != "color" || err.Msg != "invalid color name or hex color format" {
					t.Fatalf("code %d: got %v", i, err)
				}
			default:
				if err != nil {
					t.Error("code:\n", code)
					t.Error(err)
				}
			}
		})
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name string
		code string
		want *corexgo.LineError
	}{
		{
			name: "undefined identifier",
			code: "color \"black\"\ncc",
			want: &corexgo.LineError{Number: 2, Msg: "undefined: cc"},
		},
		{
			name: "syntax error",
			code: "color \"black\"\ncolor (",
			want: &corexgo.LineError{Number: 2, Msg: "expected operand, found 'EOF'"},
		},
		{
			name: "too many arguments",
			code: "color \"black\"\ncircle 1, 2, 3, 4",
			want: &corexgo.LineError{Number: 2, Msg: "too many arguments in call to this.Circle"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got := Run(tt.code)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Run() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRunConcurrent(t *testing.T) {
	const n = 12 // exceeds maxConcurrentRuns to exercise slot waiting
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			color := fmt.Sprintf("#%02x%02x%02x", i+1, i+2, i+3)
			c, err := Run(fmt.Sprintf("color %q\ncircle %d, 0, 10\nfill", color, i*100))
			if err != nil {
				t.Errorf("Run(%d): %v", i, err)
				return
			}
			svg := string(c.Drawing.SVG(false))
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
