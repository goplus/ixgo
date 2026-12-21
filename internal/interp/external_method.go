package interp

import "reflect"

// AdaptExternalMethodReceiver replaces the receiver while preserving the host
// signature, including an optional frame parameter and the variadic tail.
func AdaptExternalMethodReceiver(ext reflect.Value, typ reflect.Type, receiver func(reflect.Value) reflect.Value) reflect.Value {
	ft := ext.Type()
	recv := 0
	if HasFrameParameter(ft) {
		recv = 1
	}
	in := make([]reflect.Type, ft.NumIn())
	for j := range in {
		in[j] = ft.In(j)
	}
	in[recv] = typ
	out := make([]reflect.Type, ft.NumOut())
	for j := range out {
		out[j] = ft.Out(j)
	}
	return reflect.MakeFunc(reflect.FuncOf(in, out, ft.IsVariadic()), func(args []reflect.Value) []reflect.Value {
		args[recv] = receiver(args[recv])
		if ft.IsVariadic() {
			return ext.CallSlice(args)
		}
		return ext.Call(args)
	})
}
