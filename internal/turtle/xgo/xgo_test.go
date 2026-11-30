package xgo

import (
	"testing"

	api "github.com/zrcoder/ndor/api/turtle"
	turtleexamples "github.com/zrcoder/ndor/internal/examples/turtle"
)

func TestRunLoop(t *testing.T) {
	api.CmdQueue = nil
	code := `for i := 0; i < 4; i++ {
	step(5)
	right(90)
}`
	if err := Run(code); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got, want := len(api.CmdQueue), 8; got != want {
		t.Fatalf("got %d commands, want %d", got, want)
	}
}

func TestRunCommandStyle(t *testing.T) {
	api.CmdQueue = nil
	code := `color "red"
step 10
right 90
step -5
left 45`
	if err := Run(code); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got, want := len(api.CmdQueue), 5; got != want {
		t.Fatalf("got %d commands, want %d", got, want)
	}
}

func TestStepSign(t *testing.T) {
	api.CmdQueue = nil
	if err := Run("step 3\nstep -3"); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(api.CmdQueue) != 2 {
		t.Fatalf("got %d commands, want 2", len(api.CmdQueue))
	}
	if c := api.CmdQueue[0]; c.Kind != "step" || c.Val != 3 {
		t.Fatalf("step 3 => %+v, want step 3", c)
	}
	if c := api.CmdQueue[1]; c.Kind != "step" || c.Val != -3 {
		t.Fatalf("step -3 => %+v, want step -3", c)
	}
}

func TestStepAcceptsInt(t *testing.T) {
	api.CmdQueue = nil
	if err := Run("n := 2\nstep n * 10\nstep 5\nstep 2.5"); err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := []float64{20, 5, 2.5}
	if len(api.CmdQueue) != len(want) {
		t.Fatalf("got %d commands, want %d: %+v", len(api.CmdQueue), len(want), api.CmdQueue)
	}
	for i, v := range want {
		if c := api.CmdQueue[i]; c.Kind != "step" || c.Val != v {
			t.Fatalf("step %d = %+v, want step %v", i, c, v)
		}
	}
}

func TestRunErrorLine(t *testing.T) {
	err := Run("step 5\ncc")
	if err == nil || err.Error() != "Line 2: undefined: cc" {
		t.Fatalf("got %v, want Line 2: undefined: cc", err)
	}
}

func TestExamples(t *testing.T) {
	for _, name := range turtleexamples.DefaultNames {
		api.CmdQueue = nil
		if err := Run(turtleexamples.Default[name]); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if len(api.CmdQueue) == 0 {
			t.Errorf("%s: no commands produced", name)
		}
	}
}
