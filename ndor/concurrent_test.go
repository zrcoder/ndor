package ndor

import (
	"fmt"
	"strings"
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
			color := fmt.Sprintf("#%02x%02x%02x", i+1, i+2, i+3)
			d, lineErr := Compile(fmt.Sprintf("color %q\ntext %q, %d, 0\nfill", color, color, i*100))
			if lineErr != nil {
				t.Errorf("Compile(%d): %v", i, lineErr)
				return
			}
			svg := string(d.SVG())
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
