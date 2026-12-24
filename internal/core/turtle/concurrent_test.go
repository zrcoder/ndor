package turtle

import (
	"fmt"
	"math"
	"sync"
	"testing"
)

func TestCompileConcurrent(t *testing.T) {
	const n = 12 // exceeds maxConcurrentRuns to exercise slot waiting
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			code := fmt.Sprintf("step %d\nright %d", i+1, i+90)
			p, err := Compile(code)
			if err != nil {
				t.Errorf("Compile(%d): %v", i, err)
				return
			}
			if got := p.Steps(); got != 1 {
				t.Errorf("Compile(%d): steps = %d, want 1", i, got)
			}
			if got := p.Lines(); got != 2 {
				t.Errorf("Compile(%d): lines = %d, want 2", i, got)
			}
			var dist float32
			for _, o := range p.ops {
				if o.kind == "step" {
					dist += o.val
				}
			}
			if want := float32((i + 1) * cell); math.Abs(float64(dist-want)) > 0.01 {
				t.Errorf("Compile(%d): distance = %v, want %v", i, dist, want)
			}
		}(i)
	}
	wg.Wait()
}
