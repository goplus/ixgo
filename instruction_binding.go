//go:build instruction

package ixgo

import (
	"github.com/goplus/ixgo/internal/obj"
	"go/token"
	"reflect"
)

// numericBindingInput contains the compiler-independent inputs needed to rebuild
// numeric execution plans. Types are resolved before binding; a file loader must
// resolve its type table to the same representation.
// This input is transient and is never read by an instruction executor.
type numericBindingInput struct {
	types      map[obj.Register]reflect.Type
	results    []reflect.Type
	boundaries []numericBoundary
}

type numericBoundary struct {
	reads, writes []obj.Register
}

func numericBindingEnabled(p *function) bool {
	ctx := p.Interp.ctx
	if p.nenv != 0 || p.Recover != nil || ctx.debugFunc != nil || ctx.entryFunc != nil || ctx.leaveFunc != nil || p.Interp.execution != nil || ctx.evalMode || ctx.evalCallFn != nil || ctx.Mode&EnableTracing != 0 {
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
func bindInstruction(interp *Interp, d typedInstruction) func(*frame) {
	if interp.ctx.Mode&EnableBytecodeDispatch != 0 && canDispatch(d) {
		if !supportedDispatchDescription(&d) {
			return nil
		}
		return executeDispatchedInstruction
	}
	return makeInstruction(interp, d)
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
		r := obj.Register(-1)
		if d.RuntimeBound {
			r = d.Aux.(conversionAux).RuntimeSource
		} else if len(d.Args) > 0 {
			r = d.Args[0]
		}
		return r >= 0
	}
	return true
}
