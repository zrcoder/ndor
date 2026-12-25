package xgo

import (
	"reflect"
	"strconv"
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
