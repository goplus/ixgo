/*
 * Copyright (c) 2026 The GoPlus Authors (goplus.org). All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package stackbind

import (
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/goplus/ixgo/internal/interp"
	"github.com/goplus/ixgo/internal/obj"
)

// DirectCall binds a registered host adapter to concrete stack registers.
type DirectCall func(result register, args, dests []register) interp.Instruction

// methodResolver returns an interpreted function, a host function, or a direct
// adapter. Captured calls resolve a callable target rather than an adapter.
type methodResolver func(typ reflect.Type, name string, captured bool) (any, bool)

func lookupMethod(fr *frame, recv value, typ reflect.Type, method string, source interp.Source, resolve methodResolver, captured bool) value {
	if resolve == nil {
		return fr.LookupMethod(recv, method, source)
	}
	if typ == nil {
		fr.RaiseRuntimeError(source, "invalid memory address or nil pointer dereference")
	}
	if target, ok := fr.LookupBoundMethod(typ, method); ok {
		return target
	}
	if target, ok := resolve(typ, method, captured); ok {
		return target
	}
	return fr.LookupNativeMethod(typ, method, source)
}

func bindInvoke(recv, result register, method string, args, dests []register, source interp.Source, resolve methodResolver, version func() uint64) interp.Instruction {
	args = append([]register{recv}, args...)
	type binding struct {
		typ reflect.Type
		ver uint64
		run interp.Instruction
	}
	var first atomic.Pointer[binding]
	var others sync.Map // reflect.Type -> *binding
	miss := func(fr *frame, typ reflect.Type, v value, ver uint64) {
		if cached, ok := others.Load(typ); ok {
			bound := cached.(*binding)
			if bound.ver == ver {
				bound.run(fr)
				return
			}
		}
		var run interp.Instruction
		switch target := lookupMethod(fr, v, typ, method, source, resolve, false).(type) {
		case *interp.Function:
			if target.Results == 1 && target.Args == 2 && target.Env == 0 && len(args) == 2 && result >= 0 && dests == nil {
				run = bindSingleArgMethod(target, args[0], args[1], result)
			} else {
				run = bindStaticCall(target, result, args, dests)
			}
		case reflect.Value:
			run = BindExternal(target, result, args, dests)
		case DirectCall:
			run = target(result, args, dests)
		default:
			return // lookup reported an error
		}
		bound := &binding{typ: typ, ver: ver, run: run}
		others.Store(typ, bound)
		if b := first.Load(); b == nil || b.ver != ver {
			first.Store(bound)
		}
		run(fr)
	}
	return func(fr *frame) {
		v := fr.Stack[recv]
		typ := reflect.TypeOf(v)
		var ver uint64
		if version != nil {
			ver = version()
		}
		if b := first.Load(); b != nil && b.typ == typ && b.ver == ver {
			b.run(fr)
			return
		}
		miss(fr, typ, v, ver)
	}
}

// bindStaticCall keeps arguments in frame registers until the target frame is allocated.
func bindStaticCall(fn *interp.Function, result register, args, dests []register) interp.Instruction {
	if fn.Results == 1 && fn.Args == 1 && fn.Env == 0 && len(args) == 1 && result >= 0 && dests == nil {
		return bindOneArg(fn, args[0], result, false)
	}
	if fn.CanRunDirect() && fn.Results == 2 && fn.Env == 0 && len(args) == fn.Args && len(dests) == 2 && dests[0] >= 0 && dests[1] >= 0 {
		switch len(args) {
		case 1:
			return bindOneArgTwoResult(fn, args[0], dests[0], dests[1])
		case 2:
			return bindTwoArgTwoResult(fn, args[0], args[1], dests[0], dests[1])
		}
	}
	return func(caller *frame) { fn.Call(caller, result, args, dests, nil) }
}

// bindDynamicCall invokes an interpreted closure or a native function stored in a register.
func bindDynamicCall(target, result register, args, dests []register) interp.Instruction {
	return func(fr *frame) { fr.CallDynamic(fr.Get(target), result, args, dests) }
}

func bindOneArg(fn *interp.Function, arg, result register, poolOnly bool) interp.Instruction {
	if !fn.CanRunDirect() {
		return func(caller *frame) { fn.Call(caller, result, []register{arg}, nil, nil) }
	}
	if poolOnly || !fn.FrameCacheSafe {
		return bindOneArgPool(fn, arg, result)
	}
	return bindOneArgCached(fn, arg, result)
}

func bindOneArgPool(fn *interp.Function, arg, result register) interp.Instruction {
	return func(caller *frame) {
		if caller.DeferID != 0 || caller.Cancellation() != nil {
			fn.Call(caller, result, []register{arg}, nil, nil)
			return
		}
		fr := fn.AllocFrame(caller)
		fr.Stack[1] = caller.Stack[arg]
		instrs := fn.Instructions
		for fr.PC != obj.InvalidPC {
			instruction := instrs[fr.PC]
			fr.PC++
			instruction(fr)
		}
		caller.Stack[result] = fr.Stack[0]
		fn.DeleteFrame(caller, fr)
	}
}

func bindOneArgCached(fn *interp.Function, arg, result register) interp.Instruction {
	return func(caller *frame) {
		if caller.DeferID != 0 || caller.Cancellation() != nil {
			fn.Call(caller, result, []register{arg}, nil, nil)
			return
		}
		fr := fn.AllocFrameFromCaller(caller)
		fr.Stack[1] = caller.Stack[arg]
		instrs := fn.Instructions
		for fr.PC != obj.InvalidPC {
			instruction := instrs[fr.PC]
			fr.PC++
			instruction(fr)
		}
		caller.Stack[result] = fr.Stack[0]
		fn.DeleteFrameToCaller(caller, fr)
	}
}

// bindOneArgTwoResult binds a call with one argument and two result registers.
func bindOneArgTwoResult(fn *interp.Function, arg, result0, result1 register) interp.Instruction {
	if fn.CanRunDirect() {
		return func(caller *frame) {
			if caller.DeferID != 0 || caller.Cancellation() != nil {
				fn.Call(caller, -1, []register{arg}, []register{result0, result1}, nil)
				return
			}
			fr := fn.AllocFrameFromCaller(caller)
			fr.Stack[2] = caller.Stack[arg]
			instructions := fn.Instructions
			for fr.PC != obj.InvalidPC {
				instruction := instructions[fr.PC]
				fr.PC++
				instruction(fr)
			}
			caller.Stack[result0], caller.Stack[result1] = fr.Stack[0], fr.Stack[1]
			fn.DeleteFrameToCaller(caller, fr)
		}
	}
	return func(caller *frame) {
		fn.Call(caller, -1, []register{arg}, []register{result0, result1}, nil)
	}
}

// bindTwoArgTwoResult binds a call with two argument and two result registers.
func bindTwoArgTwoResult(fn *interp.Function, arg0, arg1, result0, result1 register) interp.Instruction {
	if fn.CanRunShortLeaf() {
		return func(caller *frame) {
			if caller.DeferID != 0 || caller.Cancellation() != nil {
				fn.Call(caller, -1, []register{arg0, arg1}, []register{result0, result1}, nil)
				return
			}
			fr := fn.AllocFrameFromCaller(caller)
			fr.Stack[2], fr.Stack[3] = caller.Stack[arg0], caller.Stack[arg1]
			instructions := fn.Instructions
			for fr.PC != obj.InvalidPC {
				instruction := instructions[fr.PC]
				fr.PC++
				instruction(fr)
			}
			caller.Stack[result0], caller.Stack[result1] = fr.Stack[0], fr.Stack[1]
			fn.DeleteFrameToCaller(caller, fr)
		}
	}
	return func(caller *frame) {
		fn.Call(caller, -1, []register{arg0, arg1}, []register{result0, result1}, nil)
	}
}

// bindSingleArgMethod fixes the receiver, argument, and result registers while
// preserving the regular runner for recovery, tracking, and exit checks.
func bindSingleArgMethod(fn *interp.Function, recv, arg, result register) interp.Instruction {
	return func(caller *frame) {
		if caller.DeferID != 0 {
			fn.Call(caller, result, []register{recv, arg}, nil, nil)
			return
		}
		if fn.FrameCacheSafe && caller.Function != nil && caller.Function.ChildFrame >= 0 {
			runSingleArgMethodFromCaller(caller, fn, recv, arg, result)
			return
		}
		fr := fn.AllocFrame(caller)
		fr.Stack[1], fr.Stack[2] = caller.Stack[recv], caller.Stack[arg]
		fn.Run(fr)
		if fr.PC == obj.InvalidPC {
			caller.Stack[result] = fr.Stack[0]
		}
		fn.DeleteFrame(caller, fr)
	}
}

func runSingleArgMethodFromCaller(caller *frame, fn *interp.Function, recv, arg, result register) {
	fr := fn.AllocFrameFromCaller(caller)
	fr.Stack[1], fr.Stack[2] = caller.Stack[recv], caller.Stack[arg]
	fn.Run(fr)
	if fr.PC == obj.InvalidPC {
		caller.Stack[result] = fr.Stack[0]
	}
	fn.DeleteFrameToCaller(caller, fr)
}

// BindExternal prepares reflection metadata once for a stack call site.
func BindExternal(fn reflect.Value, result register, regs, dests []register) interp.Instruction {
	typ := fn.Type()
	withFrame := interp.HasFrameParameter(typ)
	if len(regs) == 1 && !withFrame && !typ.IsVariadic() && typ.NumIn() == 1 && typ.NumOut() == 1 && result >= 0 && dests == nil {
		arg, zero := regs[0], reflect.Zero(typ.In(0))
		return func(fr *frame) {
			in := zero
			if v := fr.Stack[arg]; v != nil {
				in = reflect.ValueOf(v)
			}
			fr.Stack[result] = fr.CallExternalOne(fn, in)
		}
	}
	return func(fr *frame) {
		out := fr.CallExternal(fn, regs, withFrame)
		if dests == nil {
			if len(out) != 0 && result >= 0 {
				if len(out) == 1 {
					fr.Stack[result] = out[0].Interface()
				} else {
					values := make(interp.Tuple, len(out))
					for j, v := range out {
						values[j] = v.Interface()
					}
					fr.Stack[result] = values
				}
			}
			return
		}
		for j, dst := range dests {
			if dst >= 0 && j < len(out) {
				fr.Stack[dst] = out[j].Interface()
			}
		}
	}
}
