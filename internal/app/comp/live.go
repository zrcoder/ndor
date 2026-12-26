package comp

import (
	"github.com/egoist/mygo/ui"
)

// Rev is a revision signal for a view that keeps its state in plain fields:
// Bump makes Live make its elements again, as a frame of the old immediate
// mode ui did.
type Rev struct {
	sig *ui.Signal[int]
}

// Bump makes what Live made run again. Call it from event handlers, never
// while Live runs.
func (r *Rev) Bump() {
	r.init()
	r.sig.Set(r.sig.Peek() + 1)
}

// Live makes fn's elements, and makes them anew on Bump.
func (r *Rev) Live(fn func()) {
	r.init()
	ui.Dynamic(func() {
		r.sig.Get()
		fn()
	})
}

// Effect runs fn now and on every Bump, adding no elements.
func (r *Rev) Effect(fn func()) {
	r.init()
	ui.Effect(func() {
		r.sig.Get()
		fn()
	})
}

func (r *Rev) init() {
	if r.sig == nil {
		r.sig = ui.NewSignal(0)
	}
}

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
