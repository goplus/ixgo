//go:build !ixgo_legacy_stack

package ixgo

import "reflect"

// captureCall keeps declared result types, including a nil interface result.
func (r *Repl) captureCall(ts []reflect.Type, vs []any) {
	if !r.collectingResults() {
		return
	}
	out := make([]*Eval, len(vs))
	for i, v := range vs {
		out[i] = &Eval{v, ts[i]}
	}
	r.lastEval = out
}
