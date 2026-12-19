//go:build !ixgo_legacy_stack

package ixgo

import (
	"fmt"
	"reflect"

	"golang.org/x/tools/go/ssa"
)

func (r *Repl) runRevision(pkg *ssa.Package) (Compiler, *Interp, error) {
	if r.session == nil {
		name, backend, err := registeredBackends.selectBackend(r.ctx.Backend)
		if err != nil {
			return nil, nil, err
		}
		repl, ok := backend.(REPLBackend)
		if !ok {
			return nil, nil, fmt.Errorf("ixgo: compiler backend %q does not support incremental REPL", name)
		}
		session, err := repl.NewREPLSession(r.ctx)
		if err != nil {
			return nil, nil, err
		}
		r.session = session
	}
	capture := reflect.ValueOf(func(values ...any) {
		if r.collectingResults() {
			r.lastEval = toEval(values)
		}
	})
	resolve := func(name string) (reflect.Value, bool) {
		if name == "main."+replEval {
			return capture, true
		}
		return r.ctx.LookupExternal(name)
	}
	i, err := r.session.RunRevision(pkg, REPLOptions{
		CompileOptions: CompileOptions{Config: r.ctx.interpConfig(), ResolveHost: resolve},
		Capture:        r.captureCall,
	})
	if err != nil {
		return nil, nil, err
	}
	if i.Exited() {
		return nil, nil, ExitError(i.ExitCode())
	}
	return NewCompiler(r.ctx, pkg), newInterpFacade(r.ctx, pkg, i), nil
}
