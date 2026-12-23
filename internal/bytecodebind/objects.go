package bytecodebind

import (
	"fmt"
	"go/parser"
	"reflect"
	"slices"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func bindObject(d *bytecodeexec.Instruction, a bc.Aux, rt runtimeType, dec *bc.TypeIndex, funcs []*interp.Function, opts Options, target *interp.Function, valid func(obj.Register) bool) error {
	invalid := func() error { return fmt.Errorf("invalid operands") }
	if d.Op == obj.OpDebugRef {
		if opts.Config.ExecutionTracker == nil && opts.Debug == nil {
			return nil
		}
		debug := &bytecodeexec.DebugInstruction{Tracker: opts.Config.ExecutionTracker, Hook: opts.Debug, Operand: -1}
		fset := target.Metadata.FileSet
		if debug.Tracker != nil && fset != nil {
			debug.Position = fset.Position(a.Pos)
		}
		if debug.Tracker != nil && !debug.Tracker.Accepts(debug.Position) {
			debug.Tracker = nil
		}
		if debug.Hook != nil {
			debug.Event = bytecodeexec.DebugRef{Function: d.Source.Function, FileSet: fset, Pos: a.Pos, IsAddr: a.IsAddr()}
			if a.Expr != "" {
				expr, err := parser.ParseExpr(a.Expr)
				if err != nil {
					return err
				}
				debug.Event.Expr = expr
			}
			if a.Object.Kind != bc.DebugObjectNone {
				t, err := dec.Type(a.Object.Type)
				if err != nil {
					return err
				}
				debug.Event.Object, err = bc.DecodeDebugObject(a.Object, t)
				if err != nil {
					return err
				}
			}
			if a.Object.Kind == bc.DebugObjectVar && len(d.Args) > 0 {
				if !valid(d.Args[0]) {
					return invalid()
				}
				debug.Operand = d.Args[0]
			}
		}
		d.Debug = debug
		return nil
	}
	if !valid(d.Result) {
		return invalid()
	}
	if d.Op == obj.OpMakeClosure {
		if a.Body == 0 || uint64(a.Body) > uint64(len(funcs)) {
			return invalid()
		}
		d.Body, d.Args = funcs[a.Body-1], slices.Clone(a.Registers)
		if len(d.Args) != d.Body.Env {
			return invalid()
		}
		for _, r := range d.Args {
			if !valid(r) {
				return invalid()
			}
		}
		t, err := rt(a.Signature)
		if err != nil {
			return err
		}
		if t.Kind() != reflect.Func || t.NumIn() != d.Body.Args || t.NumOut() != d.Body.Results {
			return invalid()
		}
		d.Type = t
		return nil
	}
	if d.Op == obj.OpAlloc {
		t, err := rt(a.Target)
		if err != nil {
			return err
		}
		if t.Kind() != reflect.Pointer || len(d.Args) != 0 {
			return invalid()
		}
		d.Type = t
		return nil
	}
	if !valid(a.RuntimeSource) {
		return invalid()
	}
	d.Args = []obj.Register{a.RuntimeSource}
	src, err := rt(a.Source)
	if err != nil {
		return err
	}
	d.OperandType = src
	if d.Op == obj.OpField || d.Op == obj.OpFieldAddr {
		st := src
		if d.Op == obj.OpFieldAddr {
			if st.Kind() != reflect.Pointer {
				return invalid()
			}
			st = st.Elem()
		}
		if st.Kind() != reflect.Struct || a.Index < 0 || a.Index >= st.NumField() {
			return invalid()
		}
		d.Index = a.Index
		d.ZeroField = a.BasicBool()
		return nil
	}
	d.Type, err = rt(a.Target)
	if err != nil {
		return err
	}
	kind := src.Kind()
	arrayPtr := kind == reflect.Pointer && src.Elem().Kind() == reflect.Array
	switch d.Op {
	case obj.OpIndex, obj.OpIndexAddr:
		if !valid(a.RuntimeIndex) || !(arrayPtr || kind == reflect.Array || kind == reflect.Slice || (kind == reflect.String && d.Op == obj.OpIndex)) || (kind == reflect.Array && d.Op == obj.OpIndexAddr) {
			return invalid()
		}
		d.Args = append(d.Args, a.RuntimeIndex)
	case obj.OpSlice:
		d.MakeSliceCheck = a.MakeSliceCheck() && arrayPtr && a.RuntimeLow == -1 && a.RuntimeHigh >= 0 && a.RuntimeMax == -1
		if !(arrayPtr || kind == reflect.Slice || kind == reflect.String) || (kind == reflect.String && a.RuntimeMax != -1) {
			return invalid()
		}
		for _, r := range []obj.Register{a.RuntimeLow, a.RuntimeHigh, a.RuntimeMax} {
			if r != -1 && !valid(r) {
				return invalid()
			}
			d.Args = append(d.Args, r)
		}
	case obj.OpSliceToArrayPointer:
		if kind != reflect.Slice || d.Type.Kind() != reflect.Pointer || d.Type.Elem().Kind() != reflect.Array || !src.ConvertibleTo(d.Type) {
			return invalid()
		}
	case obj.OpConvert, obj.OpChangeType:
		if !src.ConvertibleTo(d.Type) && !bytecodeexec.PointerConversion(src.Kind(), d.Type.Kind()) && !bytecodeexec.StringSliceConversion(src, d.Type) {
			return fmt.Errorf("cannot convert %v to %v", src, d.Type)
		}
		d.Convert = bytecodeexec.BindConvert(src, d.Type)
	case obj.OpTypeAssert:
		if kind != reflect.Interface {
			return invalid()
		}
		d.CommaOK = a.CommaOk()
	}
	return nil
}
