//go:build go1.28
// +build go1.28

package simd

import (
	"reflect"
	"simd"

	"github.com/goplus/ixgo/reg"
)

// SSA names specialized receivers after the compiler-selected bridge type.
func registerBridgeMethods() {
	types := map[string]reflect.Type{
		"Int8s":    reflect.TypeFor[simd.Int8s](),
		"Int16s":   reflect.TypeFor[simd.Int16s](),
		"Int32s":   reflect.TypeFor[simd.Int32s](),
		"Int64s":   reflect.TypeFor[simd.Int64s](),
		"Uint8s":   reflect.TypeFor[simd.Uint8s](),
		"Uint16s":  reflect.TypeFor[simd.Uint16s](),
		"Uint32s":  reflect.TypeFor[simd.Uint32s](),
		"Uint64s":  reflect.TypeFor[simd.Uint64s](),
		"Float32s": reflect.TypeFor[simd.Float32s](),
		"Float64s": reflect.TypeFor[simd.Float64s](),
		"Mask8s":   reflect.TypeFor[simd.Mask8s](),
		"Mask16s":  reflect.TypeFor[simd.Mask16s](),
		"Mask32s":  reflect.TypeFor[simd.Mask32s](),
		"Mask64s":  reflect.TypeFor[simd.Mask64s](),
	}
	bindings := make(map[string]reg.DirectCallAdapter)
	for name, t := range types {
		if t.PkgPath() != "simd/internal/bridge" {
			continue
		}
		for i := 0; i < t.NumMethod(); i++ {
			m := t.Method(i).Name
			for _, prefix := range []string{"(", "(*"} {
				if a, ok := reg.LookupDirectCall(prefix + "simd." + name + ")." + m); ok {
					bindings[prefix+t.Name()+")."+m] = a
				}
			}
		}
	}
	if len(bindings) != 0 {
		reg.RegisterDirectCalls("simd/internal/bridge", bindings)
	}
}
