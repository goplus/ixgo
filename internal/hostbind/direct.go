package hostbind

import (
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/reg"
	"go/types"
)

// InvokeDirect runs an adapter with the interpreter's result-slot convention.
func InvokeDirect(fr *interp.Frame, adapter reg.DirectCallAdapter, result interp.Register, args, dests []interp.Register) {
	fr.TrackHostCaller()
	if dests == nil {
		adapter(reg.NewDirectCallContext(&fr.Stack, result, args))
		return
	}
	// Tuple elision omits the adapter's result register. Supply private storage.
	stack := append(append([]interp.Value(nil), fr.Stack...), nil)
	scratch := interp.Register(len(stack) - 1)
	adapter(reg.NewDirectCallContext(&stack, scratch, args))
	values := stack[scratch].(interp.Tuple)
	for i, dst := range dests {
		if dst >= 0 {
			fr.Set(dst, values[i])
		}
	}
}

func DirectCallTypesCompatible(isSource func(string) bool, sig *types.Signature) bool {
	if sig.Recv() != nil && !directCallTypeCompatible(isSource, sig.Recv().Type()) {
		return false
	}
	return directCallTupleCompatible(isSource, sig.Params()) && directCallTupleCompatible(isSource, sig.Results())
}

func directCallTupleCompatible(isSource func(string) bool, tuple *types.Tuple) bool {
	for i := 0; i < tuple.Len(); i++ {
		if !directCallTypeCompatible(isSource, tuple.At(i).Type()) {
			return false
		}
	}
	return true
}

func directCallTypeCompatible(isSource func(string) bool, typ types.Type) bool {
	switch t := types.Unalias(typ).(type) {
	case *types.Named:
		return t.Obj().Pkg() == nil || !isSource(t.Obj().Pkg().Path())
	case *types.Pointer:
		return directCallTypeCompatible(isSource, t.Elem())
	case *types.Slice:
		return directCallTypeCompatible(isSource, t.Elem())
	case *types.Array:
		return directCallTypeCompatible(isSource, t.Elem())
	case *types.Map:
		return directCallTypeCompatible(isSource, t.Key()) && directCallTypeCompatible(isSource, t.Elem())
	case *types.Chan:
		return directCallTypeCompatible(isSource, t.Elem())
	case *types.Signature:
		return DirectCallTypesCompatible(isSource, t)
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			if !directCallTypeCompatible(isSource, t.Field(i).Type()) {
				return false
			}
		}
	}
	return true
}
