package xgoerr

import (
	"errors"
	"go/token"
	"go/types"
	"testing"
	"time"
)

func TestFindLine(t *testing.T) {
	code := `line 1
line 2
...
color "unkown"
...`
	if got := FindLine(code, "color"); got != 4 {
		t.Errorf("FindLine() = %v, want 4", got)
	}
	if got := FindLine(code, "circle"); got != -1 {
		t.Errorf("FindLine() = %v, want -1", got)
	}
	if got := FindLine("step\t1\n", "step"); got != 1 {
		t.Errorf("FindLine() with tab = %v, want 1", got)
	}
}

func TestNewFallback(t *testing.T) {
	for _, tc := range []struct {
		msg  string
		line int
		want string
	}{
		{"main.xgo:9: undefined: terst", 9, "undefined: terst"},
		{"main_ndor.gox:2:5: undefined: cc", 2, "undefined: cc"},
		{"boom", -1, "boom"},
	} {
		e := New(errors.New(tc.msg))
		if e.Number != tc.line || e.Msg != tc.want {
			t.Errorf("New(%q) = %+v, want line %d msg %q", tc.msg, e, tc.line, tc.want)
		}
	}
}

func TestNewTypesError(t *testing.T) {
	fset := token.NewFileSet()
	f := fset.AddFile("main_ndor.gox", -1, 100)
	f.SetLines([]int{0, 10, 20})
	var err error = types.Error{
		Fset: fset,
		Pos:  f.Pos(15),
		Msg:  "declared and not used: x",
	}
	e := New(err)
	if e.Number != 2 || e.Msg != "declared and not used: x" {
		t.Fatalf("got %+v", e)
	}
}

func TestRunSlotTimeout(t *testing.T) {
	SetRunTimeout(30 * time.Millisecond)
	defer SetRunTimeout(0)

	for range maxConcurrentRuns {
		runLimit <- struct{}{}
	}
	defer func() {
		for range maxConcurrentRuns {
			<-runLimit
		}
	}()

	err := Run(".fake", "fake", "", nil)
	if !IsTimeout(err) || err.Msg != "execution timeout" {
		t.Fatalf("got %+v, want execution timeout", err)
	}
}
