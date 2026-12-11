package ixgo

// callSpecializerShape identifies a call before its instruction is built.
// It is intentionally package-private: this is an internal experiment while
// the build-time extension contract is being evaluated.
type callSpecializerShape struct {
	nargs, nres int
}

type callSpecializerFactory func(*Interp, *function, []register, []register, register) func(*frame)

var callSpecializers = map[callSpecializerShape]callSpecializerFactory{
	{1, 1}: bindOneArgOneResultCall,
	{1, 2}: makeOneArgTwoResultCall,
	{2, 2}: makeTwoArgTwoResultCall,
}

func registerCallSpecializer(shape callSpecializerShape, factory callSpecializerFactory) {
	if factory == nil {
		delete(callSpecializers, shape)
		return
	}
	callSpecializers[shape] = factory
}

func makeOneArgTwoResultCall(interp *Interp, fn *function, args, dests []register, _ register) func(*frame) {
	arg, result0, result1 := args[0], dests[0], dests[1]
	return func(fr *frame) {
		child := fn.allocFrameFromCaller(fr)
		child.stack[fn.nres] = fr.reg(arg)
		if instructionSupported && child.pfn.hasBytecodeDispatch() {
			runBytecodeDispatch(child)
		} else {
			for child.ipc != -1 {
				instr := child.pfn.Instrs[child.ipc]
				child.ipc++
				instr(child)
			}
		}
		fr.setReg(result0, child.stack[0])
		fr.setReg(result1, child.stack[1])
		fn.deleteFrameToCaller(fr, child)
	}
}

func makeTwoArgTwoResultCall(interp *Interp, fn *function, args, dests []register, _ register) func(*frame) {
	arg0, arg1, result0, result1 := args[0], args[1], dests[0], dests[1]
	return func(fr *frame) {
		child := fn.allocFrameFromCaller(fr)
		child.stack[fn.nres] = fr.reg(arg0)
		child.stack[fn.nres+1] = fr.reg(arg1)
		if instructionSupported && child.pfn.hasBytecodeDispatch() {
			runBytecodeDispatch(child)
		} else {
			for child.ipc != -1 {
				instr := child.pfn.Instrs[child.ipc]
				child.ipc++
				instr(child)
			}
		}
		fr.setReg(result0, child.stack[0])
		fr.setReg(result1, child.stack[1])
		fn.deleteFrameToCaller(fr, child)
	}
}

func bindOneArgOneResultCall(_ *Interp, fn *function, args, _ []register, result register) func(*frame) {
	return makeOneArgStackCall(fn, args[0], result)
}

// makeOneArgStackCall handles a callee with the result at slot 0 and the
// argument at slot 1.
// It uses the caller's shared spare frame when the caller and callee satisfy
// the frame-cache preconditions; otherwise it follows the normal pool path.
func makeOneArgStackCall(fn *function, arg, result register) func(*frame) {
	return func(fr *frame) {
		if fr.pfn != nil && fr.pfn.childFrameReg >= 0 && fn.frameCacheSafe {
			runOneArgStackCall(fr, fn, arg, result)
			return
		}
		child := fn.allocFrame(fr)
		child.stack[1] = fr.stack[arg]
		if instructionSupported && fn.hasBytecodeDispatch() {
			runBytecodeDispatch(child)
		} else {
			instrs := fn.Instrs
			for child.ipc != -1 {
				instr := instrs[child.ipc]
				child.ipc++
				instr(child)
			}
		}
		fr.stack[result] = child.stack[0]
		fn.deleteFrame(fr, child)
	}
}

func runOneArgStackCall(fr *frame, fn *function, arg, result register) {
	child := fn.allocFrameFromCaller(fr)
	child.stack[1] = fr.stack[arg]
	if instructionSupported && fn.hasBytecodeDispatch() {
		runBytecodeDispatch(child)
	} else {
		instrs := fn.Instrs
		for child.ipc != -1 {
			instr := instrs[child.ipc]
			child.ipc++
			instr(child)
		}
	}
	fr.stack[result] = child.stack[0]
	fn.deleteFrameToCaller(fr, child)
}
