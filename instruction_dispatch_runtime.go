//go:build instruction

package ixgo

import (
	"bytes"
	"fmt"
	"go/token"
	"go/types"
	"math"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/goplus/ixgo/internal/obj"
)

type dispatchRuntimeCall struct {
	numeric                                              atomic.Pointer[numericCallPlan]
	receiverType                                         reflect.Type
	ver                                                  uint64
	interp                                               *Interp
	result, target                                       register
	args, dests                                          []register
	body                                                 *function
	external                                             reflect.Value
	adapter                                              DirectCallAdapter
	dynamicAnalysis, withFrame, recover, special, oneArg bool
	lookup                                               func(*interpExt, interface{}) *DirectFuncVal
}
type dispatchRuntimeInvoke struct {
	last           atomic.Pointer[dispatchRuntimeCall]
	interp         *Interp
	source         obj.Source
	method         string
	result, target register
	args, dests    []register
	methods        sync.Map
}
type dispatchRuntimeBuiltin struct {
	interp *Interp
	source obj.Source
	result register
	args   []register
	aux    builtinCallAux
}
type dispatchRuntimeAsync struct {
	interp        *Interp
	desc          callDescription
	stack         register
	interfaceArgs []bool
	goCall        bool
}
type dispatchRuntimeClosure struct {
	result    register
	body      *function
	signature reflect.Type
	bindings  []register
}
type dispatchRuntimePanic struct {
	interp  *Interp
	source  obj.Source
	operand register
}
type dispatchRuntimeAssert struct {
	source          obj.Source
	result, operand register
	operands        typeAssertOperands
}
type dispatchRuntimeSelect struct {
	interp    *Interp
	result    register
	states    []selectOperands
	zeros     []reflect.Value
	recvZeros []value
	blocking  bool
}
type dispatchRuntimeDebug struct {
	debug    func(*DebugInfo)
	function string
	aux      instructionDebugRefAux
	fset     *token.FileSet
	position token.Position
	tracker  *ExecutionTracker
	operand  register
}

func executeDispatchRuntimeBuiltin(fr *frame, p *dispatchRuntimeBuiltin) {
	interp, aux, ir, ia := p.interp, p.aux, p.result, p.args
	sourceInfo := &p.source
	switch aux.Name {
	case "append":
		if len(ia) == 1 {
			fr.copyReg(ir, ia[0])
			return
		}
		arg0 := fr.reg(ia[0])
		arg1 := fr.reg(ia[1])
		v0 := reflect.ValueOf(arg0)
		v1 := reflect.ValueOf(arg1)
		if v1.Kind() == reflect.String {
			v1 = reflect.ValueOf([]byte(v1.String()))
		}
		i0 := v0.Len()
		i1 := v1.Len()
		if i0+i1 < i0 {
			panic(fr.runtimeError(sourceInfo, errAppendOutOfRange))
		}
		fr.setReg(ir, reflect.AppendSlice(v0, v1).Interface())
		return
	case "copy": // copy([]T, []T) int or copy([]byte, string) int
		arg0 := fr.reg(ia[0])
		arg1 := fr.reg(ia[1])
		fr.setReg(ir, reflect.Copy(reflect.ValueOf(arg0), reflect.ValueOf(arg1)))
		return

	case "close": // close(chan T)
		arg0 := fr.reg(ia[0])
		reflect.ValueOf(arg0).Close()
		return

	case "delete": // delete(map[K]value, K)
		arg0 := fr.reg(ia[0])
		arg1 := fr.reg(ia[1])
		m := reflect.ValueOf(arg0)
		m.SetMapIndex(mapKeyValue(m, arg1), reflect.Value{})
		return

	case "print", "println": // print(any, ...)
		ln := aux.Name == "println"
		interfaceArgs := aux.InterfaceArgs
		var buf bytes.Buffer
		for i := 0; i < len(ia); i++ {
			arg := fr.reg(ia[i])
			if i > 0 && ln {
				buf.WriteRune(' ')
			}
			if i < len(interfaceArgs) && interfaceArgs[i] {
				writeinterface(&buf, arg)
				continue
			}
			writevalue(&buf, arg, interp.config.Mode&EnablePrintAny != 0)
		}
		if ln {
			buf.WriteRune('\n')
		}
		interp.config.writeOutput(buf.Bytes())
		return

	case "len":
		arg0 := fr.reg(ia[0])
		fr.setReg(ir, reflect.ValueOf(arg0).Len())
		return

	case "cap":
		arg0 := fr.reg(ia[0])
		fr.setReg(ir, reflect.ValueOf(arg0).Cap())
		return

	case "real":
		arg0 := fr.reg(ia[0])
		c := reflect.ValueOf(arg0)
		switch c.Kind() {
		case reflect.Complex64:
			fr.setReg(ir, real(complex64(c.Complex())))
		case reflect.Complex128:
			fr.setReg(ir, real(c.Complex()))
		default:
			panic(fmt.Sprintf("real: illegal operand: %T", c))
		}
		return

	case "imag":
		arg0 := fr.reg(ia[0])
		c := reflect.ValueOf(arg0)
		switch c.Kind() {
		case reflect.Complex64:
			fr.setReg(ir, imag(complex64(c.Complex())))
		case reflect.Complex128:
			fr.setReg(ir, imag(c.Complex()))
		default:
			panic(fmt.Sprintf("imag: illegal operand: %T", c))
		}
		return

	case "complex":
		arg0 := fr.reg(ia[0])
		arg1 := fr.reg(ia[1])
		r := reflect.ValueOf(arg0)
		i := reflect.ValueOf(arg1)
		switch r.Kind() {
		case reflect.Float32:
			fr.setReg(ir, complex(float32(r.Float()), float32(i.Float())))
		case reflect.Float64:
			fr.setReg(ir, complex(r.Float(), i.Float()))
		default:
			panic(fmt.Sprintf("complex: illegal operand: %v", r.Kind()))
		}
		return

	case "panic":
		if interp.config.PanicFunc != nil {
			arg0 := fr.reg(ia[0])
			var err error = PanicError{stack: debugStack(fr), Value: arg0}
			panic(interp.handlePanic(fr, sourceInfo, err))
			return
		}
		arg0 := fr.reg(ia[0])
		panic(PanicError{stack: debugStack(fr), Value: arg0})
		return

	case "recover":
		fr.setReg(ir, doRecover(fr))
		return

	case "ssa:wrapnilchk":
		recv := fr.reg(ia[0])
		if reflect.ValueOf(recv).IsNil() {
			recvType := fr.reg(ia[1])
			methodName := fr.reg(ia[2])
			var info value
			if s, ok := recvType.(string); ok && strings.HasPrefix(s, "main.") {
				info = s[5:]
			} else {
				info = recvType
			}
			panic(fr.plainError(sourceInfo, fmt.Sprintf("value method %s.%s called using nil *%s pointer",
				recvType, methodName, info)))
		}
		fr.setReg(ir, recv)
		return

	case "Add":
		arg0 := fr.reg(ia[0])
		arg1 := fr.reg(ia[1])
		ptr := arg0.(unsafe.Pointer)
		length := asInt(arg1)
		fr.setReg(ir, unsafe.Add(ptr, length))
		return
	case "Slice":
		arg0 := fr.reg(ia[0])
		arg1 := fr.reg(ia[1])
		ptr := reflect.ValueOf(arg0)
		etyp := ptr.Type().Elem()
		length := asInt(arg1)
		if ptr.IsNil() {
			if length == 0 {
				fr.setReg(ir, reflect.New(reflect.SliceOf(etyp)).Elem().Interface())
				return
			}
			panic(fr.runtimeError(sourceInfo, "unsafe.Slice: ptr is nil and len is not zero"))
		}
		mem, overflow := mulUintptr(etyp.Size(), uintptr(length))
		if overflow || mem > -uintptr(ptr.Pointer()) {
			panic(fr.runtimeError(sourceInfo, "unsafe.Slice: len out of range"))
		}
		typ := reflect.ArrayOf(length, etyp)
		v := reflect.NewAt(typ, ptr.UnsafePointer())
		fr.setReg(ir, v.Elem().Slice(0, length).Interface())
		return
	case "SliceData":
		arg0 := fr.reg(ia[0])
		v := reflect.ValueOf(arg0)
		if v.Cap() > 0 {
			fr.setReg(ir, v.Slice(0, 1).Index(0).Addr().Interface())
		} else if v.IsNil() {
			fr.setReg(ir, reflect.Zero(reflect.PtrTo(v.Type().Elem())).Interface())
		} else {
			fr.setReg(ir, reflect.New(v.Type().Elem()).Interface())
		}
		return
	case "String":
		ptr := fr.reg(ia[0]).(*byte)
		length := asInt(fr.reg(ia[1]))
		if ptr == nil {
			if length == 0 {
				fr.setReg(ir, "")
				return
			}
			panic(fr.runtimeError(sourceInfo, "unsafe.String: ptr is nil and len is not zero"))
		}
		mem, overflow := mulUintptr(1, uintptr(length))
		if overflow || mem > -uintptr(unsafe.Pointer(ptr)) {
			panic(fr.runtimeError(sourceInfo, "unsafe.String: len out of range"))
		}
		fr.setReg(ir, unsafe.String(ptr, length))
		return
	case "StringData":
		fr.setReg(ir, unsafe.StringData(fr.string(ia[0])))
		return
	case "Sizeof", "Alignof", "Offsetof":
		if message := aux.Error; message != "" {
			panic(fr.plainError(sourceInfo, message))
			return
		}
		result := aux.Constant
		fr.setReg(ir, result)
		return
	case "clear":
		arg0 := fr.reg(ia[0])
		valueClear(reflect.ValueOf(arg0))
		return
	case "max":
		v := reflect.ValueOf(fr.reg(ia[0]))
		for i, r := range ia {
			arg := reflect.ValueOf(fr.reg(r))
			if i > 0 {
				switch v.Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					if v.Int() < arg.Int() {
						v = arg
					}
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
					if v.Uint() < arg.Uint() {
						v = arg
					}
				case reflect.Float32, reflect.Float64:
					x, y := v.Float(), arg.Float()
					if x < y || math.IsNaN(y) || x == 0 && y == 0 && !math.Signbit(y) {
						v = arg
					}
				case reflect.String:
					if v.String() < arg.String() {
						v = arg
					}
				}
			}
		}
		fr.setReg(ir, v.Interface())
		return
	case "min":
		v := reflect.ValueOf(fr.reg(ia[0]))
		for i, r := range ia {
			arg := reflect.ValueOf(fr.reg(r))
			if i > 0 {
				switch v.Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					if v.Int() > arg.Int() {
						v = arg
					}
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
					if v.Uint() > arg.Uint() {
						v = arg
					}
				case reflect.Float32, reflect.Float64:
					x, y := v.Float(), arg.Float()
					if x > y || math.IsNaN(y) || x == 0 && y == 0 && math.Signbit(y) {
						v = arg
					}
				case reflect.String:
					if v.String() > arg.String() {
						v = arg
					}
				}
			}
		}
		fr.setReg(ir, v.Interface())
		return
	case "ssa:deferstack":
		fr.setReg(ir, &fr._defer)
		return
	default:
		panic("invalid runtime builtin plan")
	}
}

func bindDispatchRuntime(interp *Interp, d *typedInstruction, debugSlots ...func(*DebugInfo)) (interface{}, bool) {
	result, args := d.Result, d.Args
	if d.RuntimeBound {
		result, args = d.RuntimeResult, d.RuntimeArgs
	}
	switch d.Op {
	case obj.OpCall:
		p := &dispatchRuntimeCall{interp: interp, result: result}
		switch aux := d.Aux.(type) {
		case builtinCallAux:
			switch aux.Name {
			case "append", "copy", "close", "delete", "print", "println", "len", "cap", "real", "imag", "complex", "panic", "recover", "ssa:wrapnilchk", "Add", "Slice", "SliceData", "String", "StringData", "Sizeof", "Alignof", "Offsetof", "clear", "max", "min", "ssa:deferstack":
			default:
				return nil, false
			}
			ir, ia := d.Result, aux.Arguments
			if aux.Runtime.Bound {
				ir, ia = aux.Runtime.Result, aux.Runtime.Arguments
			}
			source := d.Source
			source.Text = "builtin " + aux.Name
			return &dispatchRuntimeBuiltin{interp: interp, source: source, result: ir, args: ia, aux: aux}, true
		case invokeCallAux:
			if aux.Target < 0 || aux.Method == "" {
				return nil, false
			}
			target, ia, dests := aux.Target, aux.Arguments, aux.ExtractResults
			if d.RuntimeBound {
				target, ia, dests = aux.runtime.Target, aux.runtime.Arguments, aux.runtime.ExtractResults
			}
			return &dispatchRuntimeInvoke{interp: interp, source: d.Source, method: aux.Method, result: result, target: target, args: append([]register{target}, ia...), dests: dests}, true
		case dynamicCallAux:
			p.target, p.args, p.dests = aux.Target, aux.Arguments, aux.ExtractResults
			if d.RuntimeBound {
				p.target, p.args, p.dests = aux.runtime.Target, aux.runtime.Arguments, aux.runtime.ExtractResults
			}
			if p.target < 0 {
				return nil, false
			}
			p.dynamicAnalysis = supportFuncVal && interp.config.Mode&DisableDynamicFuncCallAnalysis == 0
			p.lookup = (*interpExt).getMakeFuncVal
			return p, true
		case directCallAux:
			if aux.Adapter == nil {
				return nil, false
			}
			p.adapter, p.args = aux.Adapter, aux.Arguments
			if d.RuntimeBound {
				p.args = aux.runtime.Arguments
			}
		case externalCallAux:
			p.external, p.args, p.dests = aux.External, aux.Arguments, aux.ExtractResults
			if d.RuntimeBound {
				p.args, p.dests = aux.runtime.Arguments, aux.runtime.ExtractResults
			}
			if !p.external.IsValid() || p.external.Kind() != reflect.Func {
				return nil, false
			}
			typ := p.external.Type()
			p.withFrame = typ.NumIn() > 0 && typ.In(0) == typFramePtr
		case closureCallAux:
			p.body, p.args, p.dests = aux.Body, append(append([]register(nil), aux.Arguments...), aux.Bindings...), aux.ExtractResults
			if d.RuntimeBound {
				p.args, p.dests = aux.runtime.Arguments, aux.runtime.ExtractResults
			}
			if p.body == nil {
				return nil, false
			}
		case bodyCallAux:
			p.body, p.args, p.dests = aux.Body, aux.Arguments, aux.ExtractResults
			if d.RuntimeBound {
				p.args, p.dests = aux.runtime.Arguments, aux.runtime.ExtractResults
			}
			if p.body == nil {
				return nil, false
			}
		default:
			return nil, false
		}
		bindDispatchRuntimeBody(p)
		return p, true
	case obj.OpGo, obj.OpDefer:
		p := &dispatchRuntimeAsync{interp: interp, goCall: d.Op == obj.OpGo}
		switch aux := d.Aux.(type) {
		case closureCallAux:
			if aux.Body == nil {
				return nil, false
			}
			ia, bindings := aux.Arguments, aux.Bindings
			p.stack = aux.DeferStack
			if d.RuntimeBound {
				ia = aux.runtime.Arguments
				bindings = ia[len(aux.Arguments):]
				p.stack = aux.runtime.DeferStack
			}
			p.desc = callDescription{closure: aux.Body, bindings: bindings, args: ia[:len(ia)-len(bindings)]}
		case invokeCallAux:
			target, ia, stack := aux.Target, aux.Arguments, aux.DeferStack
			if d.RuntimeBound {
				target, ia, stack = aux.runtime.Target, aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if target < 0 || aux.Method == "" {
				return nil, false
			}
			p.stack, p.desc = stack, callDescription{receiver: target, method: aux.Method, args: ia}
		case dynamicCallAux:
			target, ia, stack := aux.Target, aux.Arguments, aux.DeferStack
			if d.RuntimeBound {
				target, ia, stack = aux.runtime.Target, aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if target < 0 {
				return nil, false
			}
			p.stack, p.desc = stack, callDescription{receiver: target, args: ia}
		case directCallAux:
			target, ia, stack := aux.Target, aux.Arguments, aux.DeferStack
			if d.RuntimeBound {
				target, ia, stack = aux.runtime.Target, aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if target < 0 {
				return nil, false
			}
			p.stack, p.desc = stack, callDescription{receiver: target, args: ia}
		case builtinCallAux:
			ia := aux.Arguments
			p.stack, p.interfaceArgs = aux.DeferStack, aux.InterfaceArgs
			if d.RuntimeBound {
				ia = aux.Runtime.Arguments
			}
			p.desc = callDescription{target: &builtinDescription{name: aux.Name}, args: ia}
		case bodyCallAux:
			ia := aux.Arguments
			p.stack = aux.DeferStack
			if d.RuntimeBound {
				ia, p.stack = aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if aux.Body == nil {
				return nil, false
			}
			p.desc = callDescription{target: aux.Body, args: ia}
		case externalCallAux:
			ia := aux.Arguments
			p.stack = aux.DeferStack
			if d.RuntimeBound {
				ia, p.stack = aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if !aux.External.IsValid() {
				return nil, false
			}
			p.desc = callDescription{target: aux.External, args: ia}
		default:
			return nil, false
		}
		return p, true
	case obj.OpMakeClosure:
		aux := d.Aux.(closureAux)
		if aux.Body == nil {
			return nil, false
		}
		return &dispatchRuntimeClosure{result: result, body: aux.Body, signature: aux.Signature, bindings: aux.Bindings}, true
	case obj.OpPanic:
		operand := d.Aux.(panicAux).RuntimeValue
		if !d.RuntimeBound && len(d.Args) > 0 {
			operand = d.Args[0]
		}
		return &dispatchRuntimePanic{interp: interp, source: d.Source, operand: operand}, true
	case obj.OpTypeAssert:
		aux := d.Aux.(typeAssertAux)
		operand := aux.RuntimeSource
		if !d.RuntimeBound && len(d.Args) > 0 {
			operand = d.Args[0]
		}
		if operand < 0 || aux.Target == nil {
			return nil, false
		}
		return &dispatchRuntimeAssert{source: d.Source, result: result, operand: operand, operands: typeAssertOperands{typ: aux.Target, sourceType: aux.Source, assertedType: aux.AssertedType, commaOk: aux.CommaOk}}, true
	case obj.OpSelect:
		aux := d.Aux.(selectAux)
		p := &dispatchRuntimeSelect{interp: interp, result: result, blocking: aux.Blocking, states: make([]selectOperands, len(aux.States)), zeros: make([]reflect.Value, len(aux.States)), recvZeros: make([]value, 0, len(aux.States))}
		pos := 0
		for i, state := range aux.States {
			p.states[i] = selectOperands{channel: args[pos], dir: state.Dir, elem: state.Chan.Elem(), hasSend: state.Send != nil}
			p.zeros[i] = reflect.Zero(state.Chan.Elem())
			if state.Dir == reflect.SelectRecv {
				p.recvZeros = append(p.recvZeros, p.zeros[i].Interface())
			}
			pos++
			if state.Send != nil {
				p.states[i].send = args[pos]
			}
			pos++
		}
		return p, true
	case obj.OpDebugRef:
		aux, ok := d.Aux.(instructionDebugRefAux)
		if !ok {
			return nil, false
		}
		p := &dispatchRuntimeDebug{debug: boundDebugFunc(debugSlots), function: d.Source.Function, aux: aux, operand: -1}
		if aux.Pos == token.NoPos {
			return p, true
		}
		p.fset = interp.sourceFileSet()
		p.position, p.tracker = p.fset.Position(aux.Pos), interp.config.ExecutionTracker
		if p.tracker != nil && !p.tracker.accepts(p.position) {
			p.tracker = nil
		}
		if _, ok := aux.Object.(*types.Var); ok && len(args) != 0 {
			p.operand = args[0]
		}
		return p, true
	}
	return nil, false
}

func bindDispatchRuntimeBody(p *dispatchRuntimeCall) {
	if p.body == nil {
		return
	}
	p.recover = p.body.Recover != nil
	p.oneArg = !p.recover && p.body.nres == 1 && len(p.args) == 1 && p.args[0] >= 0 && p.result >= 0
	p.special = !p.recover && p.body.nres == 2 && len(p.dests) == 2 && p.dests[0] >= 0 && p.dests[1] >= 0 && len(p.args) >= 1 && p.args[0] >= 0 && (len(p.args) == 1 || len(p.args) == 2)
}

func executeDispatchRuntimeCall(fr *frame, p *dispatchRuntimeCall) {
	interp := p.interp
	if p.body != nil {
		if p.oneArg {
			runOneArgStackCall(fr, p.body, p.args[0], p.result)
			return
		}
		if p.special {
			child := p.body.allocFrameFromCaller(fr)
			child.stack[p.body.nres] = fr.reg(p.args[0])
			if len(p.args) == 2 && p.args[1] >= 0 {
				child.stack[p.body.nres+1] = fr.reg(p.args[1])
			}
			if len(child.pfn.dispatch) != 0 {
				runBytecodeDispatch(child)
			} else {
				for child.ipc != -1 {
					run := child.pfn.Instrs[child.ipc]
					child.ipc++
					run(child)
				}
			}
			fr.setReg(p.dests[0], child.stack[0])
			fr.setReg(p.dests[1], child.stack[1])
			p.body.deleteFrameToCaller(fr, child)
			return
		}
		if p.recover {
			switch p.body.nres {
			case 0:
				interp.callFunctionByStack0(fr, p.body, p.result, p.args)
			case 1:
				interp.callFunctionByStack1(fr, p.body, p.result, p.args)
			default:
				interp.callFunctionByStackN(fr, p.body, p.result, p.args, p.dests)
			}
		} else {
			switch p.body.nres {
			case 0:
				interp.callFunctionByStackNoRecover0(fr, p.body, p.result, p.args)
			case 1:
				interp.callFunctionByStackNoRecover1(fr, p.body, p.result, p.args)
			default:
				interp.callFunctionByStackNoRecoverN(fr, p.body, p.result, p.args, p.dests)
			}
		}
	} else if p.adapter != nil {
		interp.invokeDirectCall(fr, p.adapter, p.result, p.args)
	} else if p.external.IsValid() {
		if p.withFrame {
			interp.callExternalWithFrameByStack(fr, p.external, p.result, p.args, p.dests)
		} else {
			interp.callExternalByStack(fr, p.external, p.result, p.args, p.dests)
		}
	} else {
		fn := fr.reg(p.target)
		if p.dynamicAnalysis {
			if closure := p.lookup(&interp.interpExt, fn); closure != nil && closure.interp == interp {
				if closure.pfn.Recover == nil {
					interp.callFunctionByStackNoRecoverWithEnv(fr, closure.pfn, p.result, p.args, closure.env, p.dests)
				} else {
					interp.callFunctionByStackWithEnv(fr, closure.pfn, p.result, p.args, closure.env, p.dests)
				}
				return
			}
		}
		interp.callExternalByStack(fr, reflect.ValueOf(fn), p.result, p.args, p.dests)
	}
}

func resolveDispatchRuntimeInvoke(fr *frame, p *dispatchRuntimeInvoke) *dispatchRuntimeCall {
	v := fr.reg(p.target)
	if v == nil {
		panic(fr.runtimeError(&p.source, "invalid memory address or nil pointer dereference"))
	}
	rtype := reflect.TypeOf(v)
	ver := p.interp.overrideVersion()
	if last := p.last.Load(); last != nil && last.receiverType == rtype && last.ver == ver {
		return last
	}
	var method *dispatchRuntimeCall
	if cached, ok := p.methods.Load(rtype); ok && cached.(*dispatchRuntimeCall).ver == ver {
		method = cached.(*dispatchRuntimeCall)
	} else {
		method = &dispatchRuntimeCall{receiverType: rtype, interp: p.interp, ver: ver, result: p.result, args: p.args, dests: p.dests}
		if mset, ok := p.interp.msets[rtype]; ok {
			if body, ok := mset[p.method]; ok {
				method.body = body
				bindDispatchRuntimeBody(method)
			} else {
				ext, found := findUserMethod(p.interp, rtype, p.method)
				if !found {
					panic(fr.plainError(&p.source, fmt.Sprintf("no code for method: %v.%v", rtype, p.method)))
				}
				method.external = ext
				method.withFrame = hasFrameParam(ext)
			}
		} else if ext, found := findOverrideInvokeMethod(p.interp, rtype, p.method); found {
			method.external = ext
			method.withFrame = hasFrameParam(ext)
		} else if adapter, ok := resolveInvokeDirectCall(rtype, p.method); ok {
			method.adapter = adapter
		} else {
			ext, found := findExternMethodNative(rtype, p.method)
			if !found {
				panic(fr.plainError(&p.source, fmt.Sprintf("no code for method: %v.%v", rtype, p.method)))
			}
			method.external = ext
		}
		p.methods.Store(rtype, method)
	}
	p.last.Store(method)
	return method
}

func executeDispatchRuntimeInvoke(fr *frame, p *dispatchRuntimeInvoke) {
	method := resolveDispatchRuntimeInvoke(fr, p)
	if method.adapter != nil && p.dests != nil {
		scratch := p.result
		if scratch < 0 {
			scratch = p.target
		}
		spare := fr.reg(scratch)
		p.interp.invokeDirectCall(fr, method.adapter, scratch, p.args)
		values := fr.reg(scratch).(tuple)
		fr.setReg(scratch, spare)
		for i, dest := range p.dests {
			if dest >= 0 {
				fr.setReg(dest, values[i])
			}
		}
		return
	}
	executeDispatchRuntimeCall(fr, method)
}

func executeDispatchRuntime(fr *frame, plan interface{}) {
	switch p := plan.(type) {
	case *dispatchRuntimeCall:
		executeDispatchRuntimeCall(fr, p)
	case *dispatchRuntimeInvoke:
		executeDispatchRuntimeInvoke(fr, p)
	case *dispatchRuntimeBuiltin:
		executeDispatchRuntimeBuiltin(fr, p)
	case *dispatchRuntimeAsync:
		fn, args := p.desc.prepare(p.interp, fr)
		if p.goCall {
			root := rootFrame()
			run := p.interp.prepareGoCall(root, fn, args, p.interfaceArgs)
			p.interp.startGo(root, run)
		} else {
			d := &_defer{fn: fn, args: args, interfaceArgs: p.interfaceArgs}
			if p.stack < 0 {
				d.tail, fr._defer = fr._defer, d
			} else {
				head, ok := deferStackHead(fr.reg(p.stack))
				if !ok {
					panic("range-over-func defer: missing deferstack token")
				}
				pushDeferAt(head, d)
			}
		}
	case *dispatchRuntimeClosure:
		var env []value
		for _, binding := range p.bindings {
			env = append(env, fr.reg(binding))
		}
		fr.setReg(p.result, p.body.makeFunction(p.signature, env).Interface())
	case *dispatchRuntimePanic:
		var err error = PanicError{stack: debugStack(fr), Value: fr.reg(p.operand)}
		if p.interp.config.PanicFunc != nil {
			err = p.interp.handlePanic(fr, &p.source, err)
		}
		panic(err)
	case *dispatchRuntimeAssert:
		fr.setReg(p.result, typeAssert(fr, &p.source, p.operands, fr.reg(p.operand)))
	case *dispatchRuntimeSelect:
		cases := make([]reflect.SelectCase, 0, len(p.states)+1)
		if !p.blocking {
			cases = append(cases, reflect.SelectCase{Dir: reflect.SelectDefault})
		}
		for i, state := range p.states {
			var send reflect.Value
			if state.hasSend {
				if v := fr.reg(state.send); v != nil {
					send = reflect.ValueOf(v)
				} else {
					send = p.zeros[i]
				}
			}
			cases = append(cases, reflect.SelectCase{Dir: state.dir, Chan: reflect.ValueOf(fr.reg(state.channel)), Send: send})
		}
		if p.interp.gcEnabled {
			fr.gcFrames()
		}
		chosen, recv, ok := reflect.Select(cases)
		if !p.blocking {
			chosen--
		}
		values := make(tuple, 2+len(p.recvZeros))
		values[0], values[1] = chosen, ok
		copy(values[2:], p.recvZeros)
		recvIndex := 2
		for i, state := range p.states {
			if state.dir == reflect.SelectRecv {
				if i == chosen && ok {
					values[recvIndex] = recv.Interface()
				}
				recvIndex++
			}
		}
		fr.setReg(p.result, values)
	case *dispatchRuntimeDebug:
		if p.aux.Pos == token.NoPos {
			return
		}
		if p.tracker != nil {
			p.tracker.setPosition(fr, p.position)
		}
		if p.debug != nil {
			debug := p.debug
			info := &DebugInfo{function: p.function, pos: p.aux.Pos, object: p.aux.Object, Expr: p.aux.Expr, IsAddr: p.aux.IsAddr, fset: p.fset}
			if variable, ok := p.aux.Object.(*types.Var); ok && p.operand >= 0 {
				info.toValue = func() (*types.Var, interface{}, bool) { return variable, fr.reg(p.operand), true }
			}
			debug(info)
		}
	default:
		panic("invalid runtime dispatch plan")
	}
}
