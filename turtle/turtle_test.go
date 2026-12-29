package turtle

import (
	"strings"
	"testing"
)

func TestCompile(t *testing.T) {
	p, err := Compile("step 10\nleft 90\nstep 5")
	if err != nil {
		t.Fatal(err)
	}
	if p == nil {
		t.Fatal("no program")
	}
	if svg := string(p.SVG(false)); !strings.Contains(svg, "<svg") {
		t.Fatalf("not an SVG: %.120q", svg)
	}
}

func TestEmpty(t *testing.T) {
	_, err := Compile("   ")
	if err == nil {
		t.Fatal("expected error")
	}
}
