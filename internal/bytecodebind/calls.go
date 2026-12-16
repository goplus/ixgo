package bytecodebind

import (
	"fmt"
	"reflect"
	"slices"

	bc "github.com/goplus/ixgo/internal/bytecode"
	"github.com/goplus/ixgo/internal/bytecodeexec"
	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

func bindSpecialCall(d *bytecodeexec.Instruction, a bc.Aux, f bc.Function, funcs []*interp.Function, rt func(bc.TypeID) (reflect.Type, error), valid func(obj.Register) bool) error {
	plan := new(bytecodeexec.CallPlan)
	call := a.Call.Runtime
	d.Target, d.DeferStack = -1, -1
	d.Args, d.Dests = slices.Clone(call.Arguments), slices.Clone(call.ExtractResults)
	if d.Op == obj.OpDefer {
		d.DeferStack = call.DeferStack
		if a.Kind == bc.AuxBuiltinCall {
			// Builtins have their own bound registers; the owner is in CallAux.
			d.DeferStack = a.Call.DeferStack
		}
		if (d.DeferStack == -1 && !f.Recover) || (d.DeferStack != -1 && !valid(d.DeferStack)) {
			return fmt.Errorf("invalid defer stack register")
		}
	}
	var results int
	switch a.Kind {
	case bc.AuxClosureCall:
		if a.Body == 0 || uint64(a.Body) > uint64(len(funcs)) || funcs[a.Body-1] == nil {
			return fmt.Errorf("invalid closure body")
		}
		body := funcs[a.Body-1]
		if len(d.Args) != body.Args+body.Env || len(a.Registers) != body.Env {
			return fmt.Errorf("invalid closure call layout")
		}
		plan.Closure, results = body, body.Results
	case bc.AuxInvokeCall:
		d.Target = call.Target
		if a.Method == "" || !valid(d.Target) {
			return fmt.Errorf("invalid method invocation")
		}
		sig, err := rt(a.Call.Signature)
		if err != nil {
			return err
		}
		if sig == nil || sig.Kind() != reflect.Func || len(d.Args) != sig.NumIn() {
			return fmt.Errorf("invalid method invocation signature")
		}
		plan.Method, results = a.Method, sig.NumOut()
		d.Args = append([]obj.Register{d.Target}, d.Args...)
	case bc.AuxBuiltinCall:
		d.Args = slices.Clone(a.Call.Arguments)
		if a.BuiltinRuntime.Bound {
			d.Args = slices.Clone(a.BuiltinRuntime.Arguments)
			d.Result = a.BuiltinRuntime.Result
		}
		if d.Args == nil {
			d.Args = []obj.Register{}
		}
		d.Source.Text = "builtin " + a.Call.Name
		builtin, n, err := bytecodeexec.BindBuiltinCall(a.Call.Name, d.Source, len(d.Args), d.Op != obj.OpCall, a.InterfaceArgs, a.BuiltinConstant, a.Error)
		if err != nil {
			return err
		}
		plan.Builtin, results = builtin, n
	default:
		return fmt.Errorf("unsupported call kind %s", a.Kind)
	}
	for _, r := range d.Args {
		if !valid(r) {
			return fmt.Errorf("invalid call argument register")
		}
	}
	if d.Op == obj.OpCall {
		if d.Result != -1 && !valid(d.Result) {
			return fmt.Errorf("invalid call result register")
		}
		if d.Dests != nil && len(d.Dests) != results {
			return fmt.Errorf("invalid call result layout")
		}
		for _, r := range d.Dests {
			if r != -1 && !valid(r) {
				return fmt.Errorf("invalid call extract register")
			}
		}
	} else if d.Dests != nil {
		return fmt.Errorf("invalid asynchronous call result layout")
	}
	d.Call = plan
	return nil
}
