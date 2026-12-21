package stack

import (
	"reflect"

	"github.com/goplus/ixgo/internal/hostbind"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/stackbind"
	"github.com/goplus/ixgo/reg"
	"golang.org/x/tools/go/ssa"
)

func (b *compilation) directCall(fn *ssa.Function) (stackbind.DirectCall, bool) {
	if _, ok := b.external(fn.String()); ok || b.links.Function(fn) != nil {
		return nil, false
	}
	if adapter, ok := reg.LookupDirectCall(fn.String()); ok && hostbind.DirectCallTypesCompatible(func(path string) bool { return b.compiler.ctx.SourcePackage(path) != nil }, fn.Signature) {
		return bindDirectCall(adapter), true
	}
	return nil, false
}

func (b *compilation) resolveMethod(typ reflect.Type, name string, captured bool) (any, bool) {
	if !captured {
		if adapter, ok := reg.LookupDirectCallMethod(typ, name); ok {
			return bindDirectCall(adapter), true
		}
	}
	return nil, false
}

func bindDirectCall(adapter reg.DirectCallAdapter) stackbind.DirectCall {
	return func(result interp.Register, args, dests []interp.Register) interp.Instruction {
		return func(fr *interp.Frame) {
			hostbind.InvokeDirect(fr, adapter, result, args, dests)
		}
	}
}
