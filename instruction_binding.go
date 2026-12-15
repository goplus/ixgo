//go:build instruction

package ixgo

import (
	"go/token"
	"go/types"
	"reflect"

	"github.com/goplus/ixgo/internal/obj"
)

// numericBindingInput contains the compiler-independent inputs needed to rebuild
// numeric execution plans. Types are resolved before binding; a file loader must
// resolve its type table to the same representation.
// This input is transient and is never read by an instruction executor.
type numericBindingInput struct {
	types      map[register]reflect.Type
	results    []reflect.Type
	boundaries []numericBoundary
}

type numericBoundary struct {
	reads, writes []register
}

func numericBindingEnabled(p *function) bool {
	if p.nenv != 0 || p.Recover != nil || p.Interp.observable || p.Interp.config.ExecutionTracker != nil {
		return false
	}
	// Wrappers can run injected defers or reload named results.
	for _, d := range p.dispatch {
		if d.execute != nil {
			return false
		}
	}
	return true
}

// bindInstruction selects an executor using resolved runtime descriptions only.
func bindInstruction(interp *Interp, d typedInstruction, debug ...func(*DebugInfo)) func(*frame) {
	if interp.config.Mode&EnableBytecodeDispatch != 0 && canDispatch(d) {
		if !supportedDispatchDescription(&d) {
			return nil
		}
		return executeDispatchedInstruction
	}
	return makeInstruction(interp, d, debug...)
}

// Keep unsupported operator shapes and missing interface operands as load-time errors.
func supportedDispatchDescription(d *typedInstruction) bool {
	switch d.Op {
	case obj.OpBinOp:
		a := d.Aux.(binaryOpAux)
		if a.Type == nil {
			return false
		}
		k := a.Type.Kind()
		integer := k >= reflect.Int && k <= reflect.Uintptr
		real := integer || k == reflect.Float32 || k == reflect.Float64
		number := real || k == reflect.Complex64 || k == reflect.Complex128
		switch a.Op {
		case token.ADD:
			return number || k == reflect.String
		case token.SUB, token.MUL, token.QUO:
			return number
		case token.REM, token.AND, token.OR, token.XOR, token.AND_NOT, token.SHL, token.SHR:
			return integer
		case token.LSS, token.LEQ, token.GTR, token.GEQ:
			return real || k == reflect.String
		case token.EQL, token.NEQ:
			return true
		}
		return false
	case obj.OpUnOp:
		a := d.Aux.(unaryOpAux)
		if a.Type == nil {
			return false
		}
		k := a.Type.Kind()
		switch a.Op {
		case token.SUB:
			return k >= reflect.Int && k <= reflect.Complex128 && k != reflect.String
		case token.XOR:
			return k >= reflect.Int && k <= reflect.Uintptr
		case token.NOT:
			return k == reflect.Bool
		case token.MUL:
			return k == reflect.Ptr
		case token.ARROW:
			return k == reflect.Chan
		}
		return false
	case obj.OpChangeInterface, obj.OpMakeInterface:
		r := register(-1)
		if d.RuntimeBound {
			r = d.Aux.(conversionAux).RuntimeSource
		} else if len(d.Args) > 0 {
			r = d.Args[0]
		}
		return r >= 0
	}
	return true
}

// bytecodeBindings holds the executable method index shared with the linker.
// A non-nil map also identifies linked programs that define no methods.
type bytecodeBindings struct {
	loadedMethods map[string]*function
}

func (b *bytecodeBindings) hasLoadedBytecode() bool { return b.loadedMethods != nil }

func bytecodeMethodKey(t types.Type, name string) string {
	return types.TypeString(t, func(p *types.Package) string { return p.Path() }) + "." + name
}
func (o *bytecodeBindings) lookupBytecodeMethod(method *types.Func) *function {
	if len(o.loadedMethods) != 0 {
		if recv := method.Signature().Recv(); recv != nil {
			return o.loadedMethods[bytecodeMethodKey(recv.Type(), method.Name())]
		}
	}
	return nil
}
