package comp

import "github.com/egoist/mygo/ui"

// WatchChange skips the first apply (initial signal values).
func WatchChange[T comparable](compute func() T, apply func(v, prev T)) {
	first := true
	ui.Watch(compute, func(v, prev T) {
		if first {
			first = false
			return
		}
		apply(v, prev)
	})
}
