//go:build instruction

package ixgo

import (
	"bytes"
	"fmt"
	"github.com/goplus/ixgo/internal/obj"
	"go/token"
	"go/types"
	"math"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/visualfc/xtype"
)

// makeInstruction binds execution metadata to the supplied runtime context.
// It returns nil when the description has no executor implementation.
// The instruction compiler reports unsupported descriptions as build errors.
func makeInstruction(interp *Interp, d typedInstruction) func(*frame) {
	result, args := d.Result, d.Args
	if d.RuntimeBound {
		result, args = d.RuntimeResult, d.RuntimeArgs
	}
	switch d.Op {
	case obj.OpAlloc:
		aux := d.Aux.(creationAux)
		typ := aux.Target
		t, pt := xtype.TypeOfType(typ.Elem()), xtype.TypeOfType(typ)
		if aux.Heap {
			return func(fr *frame) { fr.setReg(result, xtype.New(t, pt)) }
		}
		zero := reflect.Zero(typ.Elem())
		return func(fr *frame) {
			if v := fr.reg(result); v != nil {
				reflect.ValueOf(v).Elem().Set(zero)
			} else {
				fr.setReg(result, xtype.New(t, pt))
			}
		}
	case obj.OpMakeChan:
		diagnostic := d.Source
		sourceInfo := &diagnostic
		typ, size := d.Aux.(creationAux).Target, args[0]
		channelType := typ
		if typ.ChanDir() != reflect.BothDir {
			channelType = reflect.ChanOf(reflect.BothDir, typ.Elem())
		}
		return func(fr *frame) {
			buffer := asInt(fr.reg(size))
			if buffer < 0 {
				panic(fr.runtimeError(sourceInfo, "makechan: size out of range"))
			}
			ch := reflect.MakeChan(channelType, buffer)
			if channelType != typ {
				ch = ch.Convert(typ)
			}
			fr.setReg(result, ch.Interface())
		}
	case obj.OpMakeMap:
		typ := d.Aux.(creationAux).Target
		if len(args) == 0 || args[0] < 0 {
			return func(fr *frame) { fr.setReg(result, reflect.MakeMap(typ).Interface()) }
		}
		reserve := args[0]
		return func(fr *frame) {
			fr.setReg(result, reflect.MakeMapWithSize(typ, asInt(fr.reg(reserve))).Interface())
		}
	case obj.OpMakeSlice:
		diagnostic := d.Source
		sourceInfo := &diagnostic
		typ, length, capacity := d.Aux.(creationAux).Target, args[0], args[1]
		return func(fr *frame) {
			n := asInt(fr.reg(length))
			if n < 0 || n >= maxMemLen {
				panic(fr.runtimeError(sourceInfo, "makeslice: len out of range"))
			}
			c := asInt(fr.reg(capacity))
			if c < 0 || c >= maxMemLen {
				panic(fr.runtimeError(sourceInfo, "makeslice: cap out of range"))
			}
			fr.setReg(result, reflect.MakeSlice(typ, n, c).Interface())
		}
	case obj.OpSelect:
		aux := d.Aux.(selectAux)
		states := make([]selectOperands, len(aux.States))
		// zeros and states have matching lengths and share each case's index.
		zeros := make([]reflect.Value, len(aux.States))
		recvZeros := make([]value, 0, len(aux.States))
		pos := 0
		for i, state := range aux.States {
			states[i] = selectOperands{channel: args[pos], dir: state.Dir, elem: state.Chan.Elem(), hasSend: state.Send != nil}
			zeros[i] = reflect.Zero(state.Chan.Elem())
			if state.Dir == reflect.SelectRecv {
				recvZeros = append(recvZeros, zeros[i].Interface())
			}
			pos++
			if state.Send != nil {
				states[i].send = args[pos]
			}
			pos++
		}
		return func(fr *frame) {
			cases := make([]reflect.SelectCase, 0, len(states)+1)
			if !aux.Blocking {
				cases = append(cases, reflect.SelectCase{Dir: reflect.SelectDefault})
			}
			for i, state := range states {
				var send reflect.Value
				if state.hasSend {
					if v := fr.reg(state.send); v != nil {
						send = reflect.ValueOf(v)
					} else {
						send = zeros[i]
					}
				}
				cases = append(cases, reflect.SelectCase{Dir: state.dir, Chan: reflect.ValueOf(fr.reg(state.channel)), Send: send})
			}
			if interp.gcEnabled {
				fr.gcFrames()
			}
			chosen, recv, ok := reflect.Select(cases)
			if !aux.Blocking {
				chosen--
			}
			values := make(tuple, 2+len(recvZeros))
			values[0], values[1] = chosen, ok
			copy(values[2:], recvZeros)
			recvIndex := 2
			for i, state := range states {
				if state.dir == reflect.SelectRecv {
					if i == chosen && ok {
						values[recvIndex] = recv.Interface()
					}
					recvIndex++
				}
			}
			fr.setReg(result, values)
		}
	case obj.OpRange:
		source := args[0]
		switch d.Aux.(rangeAux).Source.Kind() {
		case reflect.String:
			return func(fr *frame) { fr.setReg(result, &stringIter{Reader: strings.NewReader(fr.string(source))}) }
		case reflect.Map:
			return func(fr *frame) { fr.setReg(result, &mapIter{iter: reflect.ValueOf(fr.reg(source)).MapRange()}) }
		}
		return nil
	case obj.OpNext:
		source := args[0]
		if d.Aux.(nextAux).IsString {
			return func(fr *frame) { fr.setReg(result, fr.reg(source).(*stringIter).next()) }
		}
		return func(fr *frame) { fr.setReg(result, fr.reg(source).(*mapIter).next()) }
	case obj.OpExtract:
		index := d.Aux.(extractAux).Index
		if result < 0 {
			return func(*frame) {}
		}
		source := args[0]
		return func(fr *frame) { fr.setReg(result, fr.reg(source).(tuple)[index]) }
	case obj.OpMapUpdate:
		container, key, elem := args[0], args[1], args[2]
		return func(fr *frame) { setMapIndex(reflect.ValueOf(fr.reg(container)), fr.reg(key), fr.reg(elem)) }
	case obj.OpRunDefers:
		return func(fr *frame) { fr.runDefers() }
	case obj.OpDebugRef:
		functionName := d.Source.Function
		aux, ok := d.Aux.(instructionDebugRefAux)
		if !ok {
			return nil
		}
		if aux.Pos == token.NoPos {
			return func(*frame) {}
		}
		fset := interp.sourceFileSet()
		pos := fset.Position(aux.Pos)
		tracker := interp.execution
		if tracker != nil && !tracker.accepts(pos) {
			tracker = nil
		}
		operand := register(-1)
		if _, ok := aux.Object.(*types.Var); ok && len(args) != 0 {
			operand = args[0]
		}
		return func(fr *frame) {
			if tracker != nil {
				tracker.setPosition(fr, pos)
			}
			if debug := interp.ctx.debugFunc; debug != nil {
				info := &DebugInfo{function: functionName, pos: aux.Pos, object: aux.Object, Expr: aux.Expr, IsAddr: aux.IsAddr, fset: fset}
				if variable, ok := aux.Object.(*types.Var); ok && operand >= 0 {
					info.toValue = func() (*types.Var, interface{}, bool) { return variable, fr.reg(operand), true }
				}
				debug(info)
			}
		}

	case obj.OpMakeClosure:
		aux := d.Aux.(closureAux)
		if aux.Body == nil {
			return nil
		}
		body, signature, bindings, result := aux.Body, aux.Signature, aux.Bindings, d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		return func(fr *frame) {
			var env []value
			for _, binding := range bindings {
				env = append(env, fr.reg(binding))
			}
			fr.setReg(result, body.makeFunction(signature, env).Interface())
		}
	case obj.OpGo, obj.OpDefer:
		var desc callDescription
		var interfaceArgs []bool
		var stack register
		switch aux := d.Aux.(type) {
		case closureCallAux:
			if aux.Body == nil {
				return nil
			}
			args, bindings := aux.Arguments, aux.Bindings
			stack = aux.DeferStack
			if d.RuntimeBound {
				args = aux.runtime.Arguments
				bindings = args[len(aux.Arguments):]
				stack = aux.runtime.DeferStack
			}
			desc = callDescription{closure: aux.Body, bindings: bindings, args: args[:len(args)-len(bindings)]}
		case invokeCallAux:
			target, args := aux.Target, aux.Arguments
			stack = aux.DeferStack
			if d.RuntimeBound {
				target, args, stack = aux.runtime.Target, aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if target < 0 || aux.Method == "" {
				return nil
			}
			desc = callDescription{receiver: target, method: aux.Method, args: args}
		case dynamicCallAux:
			target, args := aux.Target, aux.Arguments
			stack = aux.DeferStack
			if d.RuntimeBound {
				target, args, stack = aux.runtime.Target, aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if target < 0 {
				return nil
			}
			desc = callDescription{receiver: target, args: args}
		case directCallAux:
			target, args := aux.Target, aux.Arguments
			stack = aux.DeferStack
			if d.RuntimeBound {
				target, args, stack = aux.runtime.Target, aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if target < 0 {
				return nil
			}
			// Go/defer prepare an ordinary function value, matching their
			// evaluation and recover semantics of the stack backend in opblock.go.
			desc = callDescription{receiver: target, args: args}
		case builtinCallAux:
			args := aux.Arguments
			interfaceArgs = aux.InterfaceArgs
			stack = aux.DeferStack
			if d.RuntimeBound {
				args = aux.Runtime.Arguments
			}
			desc = callDescription{target: &builtinDescription{name: aux.Name}, args: args}
		case bodyCallAux:
			args := aux.Arguments
			stack = aux.DeferStack
			if d.RuntimeBound {
				args, stack = aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if aux.Body == nil {
				return nil
			}
			desc = callDescription{target: aux.Body, args: args}
		case externalCallAux:
			args := aux.Arguments
			stack = aux.DeferStack
			if d.RuntimeBound {
				args, stack = aux.runtime.Arguments, aux.runtime.DeferStack
			}
			if !aux.External.IsValid() {
				return nil
			}
			desc = callDescription{target: aux.External, args: args}
		default:
			return nil
		}
		if d.Op == obj.OpGo {
			return instructionGoCall(interp, desc, interfaceArgs)
		}
		return instructionDeferCall(interp, desc, stack, interfaceArgs)
	case obj.OpCall:
		switch aux := d.Aux.(type) {
		case invokeCallAux:
			if aux.Target < 0 || aux.Method == "" {
				return nil
			}
			return makeInvokeInstruction(interp, d, aux)
		case builtinCallAux:
			return makeBuiltinInstruction(interp, d, aux)
		case dynamicCallAux:
			target, result, args, dests := aux.Target, d.Result, aux.Arguments, aux.ExtractResults
			if d.RuntimeBound {
				target, result, args, dests = aux.runtime.Target, d.RuntimeResult, aux.runtime.Arguments, aux.runtime.ExtractResults
			}
			if target < 0 {
				return nil
			}
			if supportFuncVal && interp.ctx.Mode&DisableDynamicFuncCallAnalysis == 0 {
				return func(fr *frame) {
					fn := fr.reg(target)
					if closure := interp.getMakeFuncVal(fn); closure != nil && closure.interp == interp {
						if closure.pfn.Recover == nil {
							interp.callFunctionByStackNoRecoverWithEnv(fr, closure.pfn, result, args, closure.env, dests)
						} else {
							interp.callFunctionByStackWithEnv(fr, closure.pfn, result, args, closure.env, dests)
						}
						return
					}
					interp.callExternalByStack(fr, reflect.ValueOf(fn), result, args, dests)
				}
			}
			return func(fr *frame) {
				interp.callExternalByStack(fr, reflect.ValueOf(fr.reg(target)), result, args, dests)
			}
		case directCallAux:
			if aux.Adapter == nil {
				return nil
			}
			args, result := aux.Arguments, d.Result
			if d.RuntimeBound {
				args, result = aux.runtime.Arguments, d.RuntimeResult
			}
			adapter := aux.Adapter
			return func(fr *frame) {
				interp.invokeDirectCall(fr, adapter, result, args)
			}
		case externalCallAux:
			ext, args, result, dests := aux.External, aux.Arguments, d.Result, aux.ExtractResults
			if d.RuntimeBound {
				args, result, dests = aux.runtime.Arguments, d.RuntimeResult, aux.runtime.ExtractResults
			}
			if !ext.IsValid() || ext.Kind() != reflect.Func {
				return nil
			}
			if typ := ext.Type(); typ.NumIn() > 0 && typ.In(0) == typFramePtr {
				return func(fr *frame) { interp.callExternalWithFrameByStack(fr, ext, result, args, dests) }
			}
			return func(fr *frame) { interp.callExternalByStack(fr, ext, result, args, dests) }
		case closureCallAux:
			result, args, dests := d.Result, append(append([]register(nil), aux.Arguments...), aux.Bindings...), aux.ExtractResults
			if d.RuntimeBound {
				result, args, dests = d.RuntimeResult, aux.runtime.Arguments, aux.runtime.ExtractResults
			}
			return makeBodyCallInstruction(interp, aux.Body, result, args, dests)
		case bodyCallAux:
			result, args, dests := d.Result, aux.Arguments, aux.ExtractResults
			if d.RuntimeBound {
				result, args, dests = d.RuntimeResult, aux.runtime.Arguments, aux.runtime.ExtractResults
			}
			return makeBodyCallInstruction(interp, aux.Body, result, args, dests)
		}
		return nil
	case obj.OpJump:
		target := d.Aux.(jumpAux).Target
		return func(fr *frame) { fr.jump(target) }
	case obj.OpIf:
		aux := d.Aux.(ifAux)
		if aux.Constant {
			if aux.Condition {
				return func(fr *frame) { fr.jump(aux.Targets[0]) }
			}
			return func(fr *frame) { fr.jump(aux.Targets[1]) }
		}
		condition := d.Args[0]
		if d.RuntimeBound && len(d.RuntimeArgs) > 0 {
			condition = d.RuntimeArgs[0]
		}
		if aux.BasicBool {
			return func(fr *frame) {
				if fr.reg(condition).(bool) {
					fr.jump(aux.Targets[0])
				} else {
					fr.jump(aux.Targets[1])
				}
			}
		}
		return func(fr *frame) {
			if fr.bool(condition) {
				fr.jump(aux.Targets[0])
			} else {
				fr.jump(aux.Targets[1])
			}
		}
	case obj.OpField, obj.OpFieldAddr:
		diagnostic := d.Source
		sourceInfo := &diagnostic
		aux := d.Aux.(fieldAux)
		source := aux.RuntimeSource
		if !d.RuntimeBound && len(d.Args) > 0 {
			source = d.Args[0]
		}
		result := d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		if d.Op == obj.OpFieldAddr && aux.Checked {
			if aux.Field == nil {
				return nil
			}
			if aux.Cached {
				return func(fr *frame) {
					receiver := fr.reg(source)
					if fr.reg(result) != nil && fr.reg(aux.ReceiverCache) == receiver {
						return
					}
					v, err := checkedFieldAddrAt(receiver, aux.Offset, aux.Field, aux.Source)
					if err != nil {
						panic(fr.runtimeError(sourceInfo, err.Error()))
					}
					fr.setReg(aux.ReceiverCache, receiver)
					fr.setReg(result, v)
				}
			}
			return func(fr *frame) {
				v, err := checkedFieldAddrAt(fr.reg(source), aux.Offset, aux.Field, aux.Source)
				if err != nil {
					panic(fr.runtimeError(sourceInfo, err.Error()))
				}
				fr.setReg(result, v)
			}
		}
		if d.Op == obj.OpFieldAddr {
			if aux.Field == nil {
				return nil
			}
			if aux.Cached {
				return func(fr *frame) {
					receiver := fr.reg(source)
					if fr.reg(result) != nil && fr.reg(aux.ReceiverCache) == receiver {
						return
					}
					v, err := fieldAddrAt(receiver, aux.Offset, aux.Field)
					if err != nil {
						panic(fr.runtimeError(sourceInfo, err.Error()))
					}
					fr.setReg(aux.ReceiverCache, receiver)
					fr.setReg(result, v)
				}
			}
			return func(fr *frame) {
				v, err := fieldAddrAt(fr.reg(source), aux.Offset, aux.Field)
				if err != nil {
					panic(fr.runtimeError(sourceInfo, err.Error()))
				}
				fr.setReg(result, v)
			}
		}
		return func(fr *frame) {
			v, err := fieldX(fr.reg(source), aux.Index)
			if err != nil {
				panic(fr.runtimeError(sourceInfo, err.Error()))
			}
			fr.setReg(result, v)
		}
	case obj.OpIndex, obj.OpIndexAddr:
		diagnostic := d.Source
		sourceInfo := &diagnostic
		isAddr := d.Op == obj.OpIndexAddr
		aux := d.Aux.(indexAux)
		source, index := aux.RuntimeSource, aux.RuntimeIndex
		if !d.RuntimeBound && len(d.Args) >= 2 {
			source, index = d.Args[0], d.Args[1]
		}
		result := d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		return func(fr *frame) {
			v := reflect.ValueOf(fr.reg(source))
			if v.Kind() == reflect.Ptr {
				v = v.Elem()
			}
			if !v.IsValid() {
				panic(fr.runtimeError(sourceInfo, "invalid memory address or nil pointer dereference"))
			}
			idx := asBound(fr.reg(index))
			if !idx.ok || idx.n >= v.Len() {
				panicIndexBound(fr, sourceInfo, idx, v.Len())
			}
			if isAddr {
				fr.setReg(result, v.Index(idx.n).Addr().Interface())
			} else {
				fr.setReg(result, v.Index(idx.n).Interface())
			}
		}
	case obj.OpLookup:
		aux := d.Aux.(lookupAux)
		source, key := aux.RuntimeSource, aux.RuntimeKey
		if !d.RuntimeBound && len(d.Args) >= 2 {
			source, key = d.Args[0], d.Args[1]
		}
		result := d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		return func(fr *frame) {
			container, k := fr.reg(source), fr.reg(key)
			rv := reflect.ValueOf(container)
			if rv.Kind() == reflect.String {
				fr.setReg(result, rv.String()[asInt(k)])
				return
			}
			mv := rv.MapIndex(mapKeyValue(rv, k))
			ok := mv.IsValid()
			var value value
			if ok {
				value = mv.Interface()
			} else {
				value = reflect.Zero(rv.Type().Elem()).Interface()
			}
			if aux.CommaOk {
				fr.setReg(result, tuple{value, ok})
			} else {
				fr.setReg(result, value)
			}
		}
	case obj.OpSlice:
		diagnostic := d.Source
		sourceInfo := &diagnostic
		aux := d.Aux.(sliceAux)
		x, low, high, max := aux.RuntimeSource, aux.RuntimeLow, aux.RuntimeHigh, aux.RuntimeMax
		if !d.RuntimeBound {
			x, low, high, max = -1, -1, -1, -1
			if len(d.Args) > 0 {
				x = d.Args[0]
			}
			pos := 1
			if aux.Low && pos < len(d.Args) {
				low = d.Args[pos]
				pos++
			}
			if aux.High && pos < len(d.Args) {
				high = d.Args[pos]
				pos++
			}
			if aux.Max && pos < len(d.Args) {
				max = d.Args[pos]
			}
		}
		// The planner reserves slots for all supplied slice operands. Missing
		// slots indicate incomplete metadata, which execution compilation rejects.
		if x < 0 || (aux.Low && low < 0) || (aux.High && high < 0) || (aux.Max && max < 0) {
			return nil
		}
		result := d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		isNamed := aux.Target.Kind() == reflect.Slice && aux.Target != reflect.SliceOf(aux.Target.Elem())
		return func(fr *frame) {
			v := slice(fr, sourceInfo, sliceOperands{low: aux.Low, high: aux.High, max: aux.Max}, aux.MakeSliceCheck, x, high, low, max)
			if isNamed {
				v = v.Convert(aux.Target)
			}
			fr.setReg(result, v.Interface())
		}
	case obj.OpChangeType:
		aux := d.Aux.(conversionAux)
		source := aux.RuntimeSource
		if !d.RuntimeBound {
			source = -1
			if len(d.Args) > 0 {
				source = d.Args[0]
			}
		}
		if source < 0 || aux.Source == nil || aux.Target == nil {
			return nil
		}
		result := d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		if scalar := makeScalarChangeInstruction(source, result, aux.Target); scalar != nil {
			return scalar
		}
		targetType := xtype.TypeOfType(aux.Target)
		zero := reflect.Zero(aux.Target).Interface()
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			switch aux.Target.Kind() {
			case reflect.Ptr, reflect.Chan, reflect.Map, reflect.Slice, reflect.UnsafePointer:
				fr.setReg(result, xtype.ConvertPtr(targetType, v))
			case reflect.Func:
				fr.setReg(result, xtype.ConvertFunc(targetType, v))
			case reflect.Struct, reflect.Array:
				fr.setReg(result, xtype.ConvertDirect(targetType, v))
			default:
				fr.setReg(result, reflect.ValueOf(v).Convert(aux.Target).Interface())
			}
		}
	case obj.OpConvert:
		aux := d.Aux.(conversionAux)
		source := aux.RuntimeSource
		if !d.RuntimeBound {
			source = -1
			if len(d.Args) > 0 {
				source = d.Args[0]
			}
		}
		if source < 0 || aux.Source == nil || aux.Target == nil {
			return nil
		}
		result := d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		sourceKind, targetKind := aux.Source.Kind(), aux.Target.Kind()
		targetType := xtype.TypeOfType(aux.Target)
		return func(fr *frame) {
			v := fr.reg(source)
			switch {
			case targetKind == reflect.UnsafePointer && sourceKind == reflect.Uintptr:
				fr.setReg(result, xtype.ConvertPtr(targetType, toUnsafePointer(fr.uintptr(source))))
			case targetKind == reflect.UnsafePointer && sourceKind == reflect.Ptr:
				fr.setReg(result, xtype.ConvertPtr(targetType, v))
			case targetKind == reflect.Uintptr && sourceKind == reflect.UnsafePointer:
				fr.setReg(result, xtype.MakeUintptr(targetType, uintptr(fr.pointer(source))))
			case targetKind == reflect.Ptr && sourceKind == reflect.UnsafePointer:
				fr.setReg(result, xtype.Make(targetType, v))
			default:
				fr.setReg(result, convert(v, aux.Target))
			}
		}
	case obj.OpSliceToArrayPointer:
		diagnostic := d.Source
		sourceInfo := &diagnostic
		aux := d.Aux.(conversionAux)
		source := aux.RuntimeSource
		if !d.RuntimeBound && len(d.Args) > 0 {
			source = d.Args[0]
		}
		if source < 0 || aux.Target == nil || aux.Target.Kind() != reflect.Pointer || aux.Target.Elem().Kind() != reflect.Array {
			return nil
		}
		result := d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		return func(fr *frame) {
			rv := reflect.ValueOf(fr.reg(source))
			if rv.Len() < aux.Target.Elem().Len() {
				panic(fr.runtimeError(sourceInfo, fmt.Sprintf(errSliceToArrayPointer, rv.Len(), aux.Target.Elem().Len())))
			}
			fr.setReg(result, rv.Convert(aux.Target).Interface())
		}
	case obj.OpChangeInterface, obj.OpMakeInterface:
		aux := d.Aux.(conversionAux)
		source := aux.RuntimeSource
		if !d.RuntimeBound && len(d.Args) > 0 {
			source = d.Args[0]
		}
		if source < 0 {
			return nil
		}
		result := d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		return func(fr *frame) { fr.setReg(result, fr.reg(source)) }
	case obj.OpTypeAssert:
		diagnostic := d.Source
		sourceInfo := &diagnostic
		aux := d.Aux.(typeAssertAux)
		source := aux.RuntimeSource
		if !d.RuntimeBound && len(d.Args) > 0 {
			source = d.Args[0]
		}
		if source < 0 || aux.Target == nil {
			return nil
		}
		result := d.Result
		if d.RuntimeBound {
			result = d.RuntimeResult
		}
		operands := typeAssertOperands{typ: aux.Target, sourceType: aux.Source, assertedType: aux.AssertedType, commaOk: aux.CommaOk}
		return func(fr *frame) {
			fr.setReg(result, typeAssert(fr, sourceInfo, operands, fr.reg(source)))
		}
	case obj.OpReturn:
		aux := d.Aux.(returnAux)
		args := d.Args
		if d.RuntimeBound && aux.RuntimeResults != nil {
			args = aux.RuntimeResults
		}
		return func(fr *frame) {
			for i, r := range args {
				if i >= aux.Results {
					break
				}
				fr.stack[i] = fr.reg(r)
			}
			fr.ipc = -1
		}
	case obj.OpPanic:
		diagnostic := d.Source
		sourceInfo := &diagnostic
		aux := d.Aux.(panicAux)
		r := aux.RuntimeValue
		if !d.RuntimeBound && len(d.Args) > 0 {
			r = d.Args[0]
		}
		return func(fr *frame) {
			var err error = PanicError{stack: debugStack(fr), Value: fr.reg(r)}
			if interp.ctx.panicFunc != nil {
				err = interp.ctx.handlePanic(fr, sourceInfo, err)
			}
			panic(err)
		}
	case obj.OpSend:
		aux := d.Aux.(sendAux)
		ic, iv := aux.RuntimeChan, aux.RuntimeValue
		if !d.RuntimeBound && len(d.Args) >= 2 {
			ic, iv = d.Args[0], d.Args[1]
		}
		return func(fr *frame) {
			c, x := fr.reg(ic), fr.reg(iv)
			ch := reflect.ValueOf(c)
			if interp.gcEnabled {
				fr.gcFrames()
			}
			if x == nil {
				ch.Send(reflect.New(ch.Type().Elem()).Elem())
			} else {
				ch.Send(reflect.ValueOf(x))
			}
		}
	case obj.OpStore:
		aux := d.Aux.(storeAux)
		ia, iv := aux.RuntimeAddress, aux.RuntimeValue
		if !d.RuntimeBound && len(d.Args) >= 2 {
			ia, iv = d.Args[0], d.Args[1]
		}
		source := d.Source
		return func(fr *frame) {
			x := reflect.ValueOf(fr.reg(ia))
			if !x.IsValid() || x.IsNil() {
				panic(fr.runtimeError(&source, "invalid memory address or nil pointer dereference"))
			}
			v := reflect.ValueOf(fr.reg(iv))
			if v.IsValid() {
				SetValue(x.Elem(), v)
			} else {
				SetValue(x.Elem(), reflect.Zero(x.Elem().Type()))
			}
		}
	case obj.OpPhi:
		aux := d.Aux.(phiAux)
		ir, ie, preds := aux.Results, aux.Edges, aux.Preds
		if d.RuntimeBound && aux.RuntimeResults != nil {
			ir, ie = aux.RuntimeResults, aux.RuntimeEdges
		}
		if len(ir) == 0 || len(ie) == 0 {
			return func(*frame) {}
		}
		if len(ir) == 1 {
			result, edges := ir[0], ie[0]
			return func(fr *frame) {
				for i, pred := range preds {
					if fr.pred == pred {
						fr.setReg(result, fr.reg(edges[i]))
						return
					}
				}
			}
		}
		if phiDirectAssignment(ir, ie) {
			type move struct{ dst, src register }
			// Snapshot direct assignments in predecessor-major order so execution
			// reads a contiguous plan instead of indexing each edge slice.
			moves := make([]move, len(preds)*len(ir))
			for j := range preds {
				for i, result := range ir {
					moves[j*len(ir)+i] = move{result, ie[i][j]}
				}
			}
			count := len(ir)
			return func(fr *frame) {
				for j, pred := range preds {
					if fr.pred == pred {
						for _, m := range moves[j*count : (j+1)*count] {
							fr.setReg(m.dst, fr.reg(m.src))
						}
						return
					}
				}
			}
		}
		return func(fr *frame) {
			predIndex := -1
			for i, pred := range preds {
				if fr.pred == pred {
					predIndex = i
					break
				}
			}
			if predIndex < 0 {
				return
			}
			if cap(fr.phiVals) < len(ir) {
				fr.phiVals = make([]value, len(ir))
			}
			// Read all edges before writing results to preserve cyclic assignments.
			values := fr.phiVals[:len(ir)]
			for i := range ir {
				values[i] = fr.reg(ie[i][predIndex])
			}
			for i := range ir {
				fr.setReg(ir[i], values[i])
			}
		}
	case obj.OpBinOp:
		return makeBinaryInstruction(d)
	case obj.OpUnOp:
		return makeUnaryInstruction(d)
	}
	return nil
}

// instructionGoCall builds the bytecode-only Go executor. Lowering keeps its
// own implementation in opblock.go.
func instructionGoCall(interp *Interp, desc callDescription, interfaceArgs []bool) func(*frame) {
	return func(fr *frame) {
		fn, args := desc.prepare(interp, fr)
		root := rootFrame()
		run := interp.prepareGoCall(root, fn, args, interfaceArgs)
		atomic.AddInt32(&interp.goroutines, 1)
		go func() {
			defer atomic.AddInt32(&interp.goroutines, -1)
			if interp.ctx.RunContext != nil {
				defer func() {
					if e := recover(); e != nil {
						interp.cherror <- PanicError{stack: debugStack(root), Value: e}
					}
				}()
			}
			run()
		}()
	}
}

// instructionDeferCall builds the bytecode-only Defer executor. Lowering keeps
// its own implementation in opblock.go.
func instructionDeferCall(interp *Interp, desc callDescription, id register, interfaceArgs []bool) func(*frame) {
	if id < 0 {
		return func(fr *frame) {
			fn, args := desc.prepare(interp, fr)
			fr._defer = &_defer{fn: fn, args: args, interfaceArgs: interfaceArgs, tail: fr._defer}
		}
	}
	return func(fr *frame) {
		fn, args := desc.prepare(interp, fr)
		d := &_defer{fn: fn, args: args, interfaceArgs: interfaceArgs}
		head, ok := deferStackHead(fr.reg(id))
		if !ok {
			panic("range-over-func defer: missing deferstack token")
		}
		pushDeferAt(head, d)
	}
}

// makeBuiltinInstruction preserves the register-based builtin fast paths.
// Layout builtins use independently computed constants/errors; unknown names
// return nil so the compiler can report unsupported descriptions.
func makeBuiltinInstruction(interp *Interp, d typedInstruction, aux builtinCallAux) func(*frame) {
	source := d.Source
	source.Text = "builtin " + aux.Name
	sourceInfo := &source
	fn := &builtinDescription{name: aux.Name}
	ir, ia := d.Result, aux.Arguments
	if aux.Runtime.Bound {
		ir, ia = aux.Runtime.Result, aux.Runtime.Arguments
	}
	switch fn.Name() {
	case "append":
		if len(ia) == 1 {
			return func(fr *frame) {
				fr.copyReg(ir, ia[0])
			}
		}
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			arg1 := fr.reg(ia[1])
			v0 := reflect.ValueOf(arg0)
			v1 := reflect.ValueOf(arg1)
			// append([]byte, ...string) []byte
			if v1.Kind() == reflect.String {
				v1 = reflect.ValueOf([]byte(v1.String()))
			}
			i0 := v0.Len()
			i1 := v1.Len()
			if i0+i1 < i0 {
				panic(fr.runtimeError(sourceInfo, errAppendOutOfRange))
			}
			fr.setReg(ir, reflect.AppendSlice(v0, v1).Interface())
		}
	case "copy": // copy([]T, []T) int or copy([]byte, string) int
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			arg1 := fr.reg(ia[1])
			fr.setReg(ir, reflect.Copy(reflect.ValueOf(arg0), reflect.ValueOf(arg1)))
		}

	case "close": // close(chan T)
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			reflect.ValueOf(arg0).Close()
		}

	case "delete": // delete(map[K]value, K)
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			arg1 := fr.reg(ia[1])
			m := reflect.ValueOf(arg0)
			m.SetMapIndex(mapKeyValue(m, arg1), reflect.Value{})
		}

	case "print", "println": // print(any, ...)
		ln := fn.Name() == "println"
		interfaceArgs := aux.InterfaceArgs
		return func(fr *frame) {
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
				writevalue(&buf, arg, interp.ctx.Mode&EnablePrintAny != 0)
			}
			if ln {
				buf.WriteRune('\n')
			}
			interp.ctx.writeOutput(buf.Bytes())
		}

	case "len":
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			fr.setReg(ir, reflect.ValueOf(arg0).Len())
		}

	case "cap":
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			fr.setReg(ir, reflect.ValueOf(arg0).Cap())
		}

	case "real":
		return func(fr *frame) {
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
		}

	case "imag":
		return func(fr *frame) {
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
		}

	case "complex":
		return func(fr *frame) {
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
		}

	case "panic":
		// Compiled panic calls use opPanic; only hand-built Call descriptions
		// reach this branch.
		if interp.ctx.panicFunc != nil {
			return func(fr *frame) {
				arg0 := fr.reg(ia[0])
				var err error = PanicError{stack: debugStack(fr), Value: arg0}
				panic(interp.ctx.handlePanic(fr, sourceInfo, err))
			}
		}
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			panic(PanicError{stack: debugStack(fr), Value: arg0})
		}

	case "recover":
		return func(fr *frame) {
			fr.setReg(ir, doRecover(fr))
		}

	case "ssa:wrapnilchk":
		return func(fr *frame) {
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
		}

	case "Add":
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			arg1 := fr.reg(ia[1])
			ptr := arg0.(unsafe.Pointer)
			length := asInt(arg1)
			fr.setReg(ir, unsafe.Add(ptr, length))
		}
	case "Slice":
		//func Slice(ptr *ArbitraryType, len IntegerType) []ArbitraryType
		//(*[len]ArbitraryType)(unsafe.Pointer(ptr))[:]
		return func(fr *frame) {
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
		}
	case "SliceData":
		// SliceData returns a pointer to the underlying array of the argument
		// slice.
		//   - If cap(slice) > 0, SliceData returns &slice[:1][0].
		//   - If slice == nil, SliceData returns nil.
		//   - Otherwise, SliceData returns a non-nil pointer to an
		//     unspecified memory address.
		// func SliceData(slice []ArbitraryType) *ArbitraryType
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			v := reflect.ValueOf(arg0)
			if v.Cap() > 0 {
				fr.setReg(ir, v.Slice(0, 1).Index(0).Addr().Interface())
			} else if v.IsNil() {
				fr.setReg(ir, reflect.Zero(reflect.PtrTo(v.Type().Elem())).Interface())
			} else {
				fr.setReg(ir, reflect.New(v.Type().Elem()).Interface())
			}
		}
	case "String":
		// String returns a string value whose underlying bytes
		// start at ptr and whose length is len.
		//
		// The len argument must be of integer type or an untyped constant.
		// A constant len argument must be non-negative and representable by a value of type int;
		// if it is an untyped constant it is given type int.
		// At run time, if len is negative, or if ptr is nil and len is not zero,
		// a run-time panic occurs.
		//
		// Since Go strings are immutable, the bytes passed to String
		// must not be modified afterwards.
		// func String(ptr *byte, len IntegerType) string
		return func(fr *frame) {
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
		}
	case "StringData":
		// StringData returns a pointer to the underlying bytes of str.
		// For an empty string the return value is unspecified, and may be nil.
		//
		// Since Go strings are immutable, the bytes returned by StringData
		// must not be modified.
		// func StringData(str string) *byte
		return func(fr *frame) {
			fr.setReg(ir, unsafe.StringData(fr.string(ia[0])))
		}
	case "Sizeof", "Alignof", "Offsetof":
		if message := aux.Error; message != "" {
			return func(fr *frame) {
				panic(fr.plainError(sourceInfo, message))
			}
		}
		result := aux.Constant
		return func(fr *frame) { fr.setReg(ir, result) }
	case "clear":
		return func(fr *frame) {
			arg0 := fr.reg(ia[0])
			valueClear(reflect.ValueOf(arg0))
		}
	case "max":
		return func(fr *frame) {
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
		}
	case "min":
		return func(fr *frame) {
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
		}
	case "ssa:deferstack":
		return func(fr *frame) {
			fr.setReg(ir, &fr._defer)
		}
	default:
		return nil
	}
}

// makeInvokeInstruction caches a bytecode executor per receiver type.
func makeInvokeInstruction(interp *Interp, d typedInstruction, aux invokeCallAux) func(*frame) {
	source := d.Source
	sourceInfo := &source
	mname := aux.Method
	ir, iv, ia, dests := d.Result, aux.Target, aux.Arguments, aux.ExtractResults
	if d.RuntimeBound {
		ir, iv, ia, dests = d.RuntimeResult, aux.runtime.Target, aux.runtime.Arguments, aux.runtime.ExtractResults
	}
	ia = append([]register{iv}, ia...)
	var methods sync.Map // map[reflect.Type]func(*frame)
	return func(fr *frame) {
		v := fr.reg(iv)
		if v == nil {
			panic(fr.runtimeError(sourceInfo, "invalid memory address or nil pointer dereference"))
		}
		rtype := reflect.TypeOf(v)
		if method, ok := methods.Load(rtype); ok {
			method.(func(*frame))(fr)
			return
		}

		var method func(*frame)
		// Find an interpreted method.
		if mset, ok := interp.msets[rtype]; ok {
			if fn, ok := mset[mname]; ok {
				method = makeBodyCallInstruction(interp, fn, ir, ia, dests)
			} else {
				ext, found := findUserMethod(rtype, mname)
				if !found {
					panic(fr.plainError(sourceInfo, fmt.Sprintf("no code for method: %v.%v", rtype, mname)))
				}
				method = func(fr *frame) {
					interp.callExternalByStack(fr, ext, ir, ia, dests)
				}
			}
		} else {
			ext, found := findExternMethod(rtype, mname)
			if !found {
				panic(fr.plainError(sourceInfo, fmt.Sprintf("no code for method: %v.%v", rtype, mname)))
			}
			if adapter, ok := resolveInvokeDirectCall(rtype, mname); ok {
				method = func(fr *frame) {
					if dests == nil {
						interp.invokeDirectCall(fr, adapter, ir, ia)
						return
					}
					// Adapters return a tuple, while invokes may elide its slot.
					scratch := ir
					if scratch < 0 {
						scratch = iv
					}
					spare := fr.reg(scratch)
					interp.invokeDirectCall(fr, adapter, scratch, ia)
					values := fr.reg(scratch).(tuple)
					fr.setReg(scratch, spare)
					for i, dest := range dests {
						if dest >= 0 {
							fr.setReg(dest, values[i])
						}
					}
				}
			} else {
				method = func(fr *frame) {
					interp.callExternalByStack(fr, ext, ir, ia, dests)
				}
			}
		}
		actual, _ := methods.LoadOrStore(rtype, method)
		actual.(func(*frame))(fr)
	}
}

// makeBodyCallInstruction constructs bytecode calls to known bodies.
func makeBodyCallInstruction(interp *Interp, body *function, result register, args, dests []register) func(*frame) {
	if body == nil {
		return nil
	}
	if body.Recover == nil {
		if run := makeInstructionBodyCallSpecializer(body, args, dests); run != nil {
			return run
		}
		switch body.nres {
		case 0:
			return func(fr *frame) { interp.callFunctionByStackNoRecover0(fr, body, result, args) }
		case 1:
			if len(args) == 1 && args[0] >= 0 && result >= 0 {
				return makeOneArgStackCall(body, args[0], result)
			}
			return func(fr *frame) { interp.callFunctionByStackNoRecover1(fr, body, result, args) }
		default:
			return func(fr *frame) { interp.callFunctionByStackNoRecoverN(fr, body, result, args, dests) }
		}
	}
	switch body.nres {
	case 0:
		return func(fr *frame) { interp.callFunctionByStack0(fr, body, result, args) }
	case 1:
		return func(fr *frame) { interp.callFunctionByStack1(fr, body, result, args) }
	default:
		return func(fr *frame) { interp.callFunctionByStackN(fr, body, result, args, dests) }
	}
}

// makeInstructionBodyCallSpecializer binds common body-call shapes without
// consulting the stack backend's specializer registry.
func makeInstructionBodyCallSpecializer(body *function, args, dests []register) func(*frame) {
	if body.Recover != nil || body.nres != 2 || len(dests) != 2 || dests[0] < 0 || dests[1] < 0 {
		return nil
	}
	if len(args) != 1 && len(args) != 2 {
		return nil
	}
	arg0, result0, result1 := args[0], dests[0], dests[1]
	arg1 := register(-1)
	if len(args) == 2 {
		arg1 = args[1]
	}
	return func(fr *frame) {
		child := body.allocFrameFromCaller(fr)
		child.stack[body.nres] = fr.reg(arg0)
		if arg1 >= 0 {
			child.stack[body.nres+1] = fr.reg(arg1)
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
		fr.setReg(result0, child.stack[0])
		fr.setReg(result1, child.stack[1])
		body.deleteFrameToCaller(fr, child)
	}
}

// BEGIN GENERATED SCALAR CHANGE INSTRUCTION
// Code generated by instruction_exec_gen.go; DO NOT EDIT.

// makeScalarChangeInstruction selects representation-preserving conversions
// during compilation. ChangeType keeps the scalar's underlying kind unchanged.
func makeScalarChangeInstruction(source, result register, target reflect.Type) func(*frame) {
	targetType := xtype.TypeOfType(target)
	zero := reflect.Zero(target).Interface()
	switch target.Kind() {
	case reflect.Bool:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Bool(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertBool(targetType, v))
		}
	case reflect.Int:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Int(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertInt(targetType, v))
		}
	case reflect.Int8:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Int8(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertInt8(targetType, v))
		}
	case reflect.Int16:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Int16(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertInt16(targetType, v))
		}
	case reflect.Int32:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Int32(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertInt32(targetType, v))
		}
	case reflect.Int64:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Int64(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertInt64(targetType, v))
		}
	case reflect.Uint:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Uint(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertUint(targetType, v))
		}
	case reflect.Uint8:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Uint8(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertUint8(targetType, v))
		}
	case reflect.Uint16:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Uint16(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertUint16(targetType, v))
		}
	case reflect.Uint32:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Uint32(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertUint32(targetType, v))
		}
	case reflect.Uint64:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Uint64(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertUint64(targetType, v))
		}
	case reflect.Uintptr:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Uintptr(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertUintptr(targetType, v))
		}
	case reflect.Float32:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Float32(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertFloat32(targetType, v))
		}
	case reflect.Float64:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Float64(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertFloat64(targetType, v))
		}
	case reflect.Complex64:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Complex64(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertComplex64(targetType, v))
		}
	case reflect.Complex128:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.Complex128(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertComplex128(targetType, v))
		}
	case reflect.String:
		if target.PkgPath() == "" {
			return func(fr *frame) {
				v := fr.reg(source)
				if v == nil {
					fr.setReg(result, zero)
					return
				}
				fr.setReg(result, xtype.String(v))
			}
		}
		return func(fr *frame) {
			v := fr.reg(source)
			if v == nil {
				fr.setReg(result, zero)
				return
			}
			fr.setReg(result, xtype.ConvertString(targetType, v))
		}
	}
	return nil
}

// END GENERATED SCALAR CHANGE INSTRUCTION
