package xgo

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	flowlib "github.com/zrcoder/ndor/internal/core/flow"
	"github.com/zrcoder/ndor/internal/core/prelude"
	corexgo "github.com/zrcoder/ndor/internal/core/xgo"
)

func TestRunContextIsolation(t *testing.T) {
	first := buildSVG(t, `node("first-only")`)
	second := buildSVG(t, `node("second-only")`)
	if !strings.Contains(first, "first-only") || strings.Contains(first, "second-only") ||
		!strings.Contains(second, "second-only") || strings.Contains(second, "first-only") {
		t.Fatalf("contexts mixed:\n%s\n---\n%s", first, second)
	}
}

func TestRunError(t *testing.T) {
	_, err := Run("node(\"A\")\ncc")
	if err == nil || err.Error() != "Line 2: undefined: cc" {
		t.Fatalf("got %v, want Line 2: undefined: cc", err)
	}
}

func TestRunConcurrent(t *testing.T) {
	const n = 16
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if i%2 == 1 {
				_, err := Run("node(\"bad\")\nundefined_call")
				if err == nil || err.Number != 2 || !strings.Contains(err.Msg, "undefined_call") {
					t.Errorf("Run(%d): got %v, want line 2 undefined_call", i, err)
				}
				return
			}
			c, err := Run(fmt.Sprintf("a := node(\"start-%02d\")\nlink a, a", i))
			if err != nil {
				t.Errorf("Run(%d): %v", i, err)
				return
			}
			d, berr := flowlib.Build(c)
			if berr != nil {
				t.Errorf("Build(%d): %v", i, berr)
				return
			}
			svg := string(d.SVG(false))
			for j := 0; j < n; j += 2 {
				if got := strings.Contains(svg, fmt.Sprintf("start-%02d", j)); got != (j == i) {
					t.Errorf("diagram %d contains start-%02d = %v", i, j, got)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestRunTimeoutAbortsLoop(t *testing.T) {
	corexgo.SetRunTimeout(80 * time.Millisecond)
	defer corexgo.SetRunTimeout(0)
	_, err := Run("for {}")
	if !corexgo.IsTimeout(err) {
		t.Fatalf("got %v, want execution timeout", err)
	}
	if svg := buildSVG(t, `node("after")`); !strings.Contains(svg, "after") {
		t.Fatal("run after timeout did not recover")
	}
}

func TestAllIconConstantsCompile(t *testing.T) {
	var b strings.Builder
	for _, name := range prelude.FlowIconConstants {
		fmt.Fprintf(&b, "node(%q).icon(%s)\n", name, name)
	}
	b.WriteString(`node("pkg").icon("package")` + "\n")
	buildSVG(t, b.String())
}

func TestRunRuntimePanicDoesNotLeakSlot(t *testing.T) {
	_, err := Run("arr := [1]\nprintln arr[9]")
	if err == nil || corexgo.IsTimeout(err) {
		t.Fatalf("got %v, want a non-timeout runtime error", err)
	}
	if svg := buildSVG(t, `node("after")`); !strings.Contains(svg, "after") {
		t.Fatal("run after runtime panic did not recover")
	}
}

func TestRegisterClassIdempotent(t *testing.T) {
	corexgo.RegisterClass(ext, "flow", appPath)
	buildSVG(t, `node("ok")`)
}

func buildSVG(t *testing.T, code string) string {
	t.Helper()
	c, lerr := Run(code)
	if lerr != nil {
		t.Fatalf("Run: %v", lerr)
	}
	d, err := flowlib.Build(c)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return string(d.SVG(false))
}
