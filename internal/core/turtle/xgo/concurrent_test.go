package xgo

import (
	"fmt"
	"sync"
	"testing"
)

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
