package main

import "sync/atomic"

type windowMaximiseRestore struct {
	pending, ready, visible, claimed atomic.Bool
}

func newWindowMaximiseRestore(maximised, hidden bool) *windowMaximiseRestore {
	r := new(windowMaximiseRestore)
	r.pending.Store(maximised)
	r.visible.Store(!hidden)
	return r
}

func (r *windowMaximiseRestore) claim() bool {
	return r.pending.Load() && r.ready.Load() && r.visible.Load() && r.claimed.CompareAndSwap(false, true)
}

func (r *windowMaximiseRestore) finished() { r.pending.Store(false) }
