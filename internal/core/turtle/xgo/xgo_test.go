package xgo

import (
	"fmt"
	"sync"
	"testing"
)

func TestRunLoop(t *testing.T) {
	code := `for i := 0; i < 4; i++ {
	step(5)
	right(90)
}`
	cmds, err := Run(code)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got, want := len(cmds), 8; got != want {
		t.Fatalf("got %d commands, want %d", got, want)
	}
}

func TestRunCommandStyle(t *testing.T) {
	code := `color "red"
step 10
right 90
step -5
left 45`
	cmds, err := Run(code)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got, want := len(cmds), 5; got != want {
		t.Fatalf("got %d commands, want %d", got, want)
	}
}

func TestStepSign(t *testing.T) {
	cmds, err := Run("step 3\nstep -3")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(cmds) != 2 {
		t.Fatalf("got %d commands, want 2", len(cmds))
	}
	if c := cmds[0]; c.Kind != "step" || c.Val != 3 {
		t.Fatalf("step 3 => %+v, want step 3", c)
	}
	if c := cmds[1]; c.Kind != "step" || c.Val != -3 {
		t.Fatalf("step -3 => %+v, want step -3", c)
	}
}

func TestStepAcceptsInt(t *testing.T) {
	cmds, err := Run("n := 2\nstep n * 10\nstep 5\nstep 2.5")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := []float64{20, 5, 2.5}
	if len(cmds) != len(want) {
		t.Fatalf("got %d commands, want %d: %+v", len(cmds), len(want), cmds)
	}
	for i, v := range want {
		if c := cmds[i]; c.Kind != "step" || c.Val != v {
			t.Fatalf("step %d = %+v, want step %v", i, c, v)
		}
	}
}

func TestRunErrorLine(t *testing.T) {
	_, err := Run("step 5\ncc")
	if err == nil || err.Error() != "Line 2: undefined: cc" {
		t.Fatalf("got %v, want Line 2: undefined: cc", err)
	}
}

func TestRunConcurrent(t *testing.T) {
	const n = 12 // exceeds maxConcurrentRuns to exercise slot waiting
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			code := fmt.Sprintf("step %d\nright %d", i+1, i+90)
			cmds, err := Run(code)
			if err != nil {
				t.Errorf("Run(%d): %v", i, err)
				return
			}
			if len(cmds) != 2 {
				t.Errorf("Run(%d): got %d commands, want 2: %+v", i, len(cmds), cmds)
				return
			}
			if c := cmds[0]; c.Kind != "step" || c.Val != float64(i+1) {
				t.Errorf("Run(%d): step = %+v, want step %d", i, c, i+1)
			}
			if c := cmds[1]; c.Kind != "turn" || c.Val != float64(-(i+90)) {
				t.Errorf("Run(%d): turn = %+v, want turn %d", i, c, -(i + 90))
			}
		}(i)
	}
	wg.Wait()
}
