package xgoerr

import (
	"errors"
	"testing"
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

func TestNewFallbackLine(t *testing.T) {
	e := New(errors.New("main.xgo:9: undefined: terst"))
	if e.Number != 9 {
		t.Fatalf("line=%d", e.Number)
	}
	if e.Msg != "undefined: terst" {
		t.Fatalf("msg=%q", e.Msg)
	}
}

func TestNewFallbackNoLine(t *testing.T) {
	e := New(errors.New("boom"))
	if e.Number != -1 || e.Msg != "boom" {
		t.Fatalf("got %+v", e)
	}
}
