package flow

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
			label := fmt.Sprintf("node-%02d", i)
			d, lineErr := Compile(fmt.Sprintf("a := node(%q)\nb := node(%q)\nlink a, b", label, label+"-end"))
			if lineErr != nil {
				t.Errorf("Compile(%d): %v", i, lineErr)
				return
			}
			svg := string(d.SVG())
			for j := range n {
				other := fmt.Sprintf("node-%02d", j)
				if got := strings.Contains(svg, other); got != (j == i) {
					t.Errorf("diagram %d holds %q = %v", i, other, got)
				}
			}
		}(i)
	}
	wg.Wait()
}
